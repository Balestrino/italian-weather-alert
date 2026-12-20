# Conservazione degli originali e spazio su disco

La manutenzione è facoltativa per ogni ambiente. L'installazione del codice lascia spenti il timer e la compressione. Gli esempi usano `development` e richiedono un amministratore. Lo script usa `scripts/compose-env.sh` ed esegue i comandi nei container già avviati. Tenere privati report, cursori e informazioni di recupero.

## Prima di modificare i dati

1. Verificare un punto di recupero recente fuori dalla VM e un ripristino isolato coerente di PostgreSQL, RustFS, configurazioni e chiavi. Seguire la [procedura PBS](pbs-recovery.md). La sola presenza del servizio di backup non dimostra che la copia sia recuperabile.
2. Identificare versioni e digest delle immagini in uso. Pianificare separatamente gli [aggiornamenti di RustFS](releases.md). Durante il passaggio sospendere la manutenzione e coordinare gli scrittori secondo la [procedura degli ambienti](environments.md).
3. Applicare le migrazioni dell'applicazione aggiornata prima della manutenzione. Verificare in `iwa_migrations` anche `storage_retention_cancellation` e `storage_conversion_journal`. Aggiornare tutti i processi che leggono o scrivono originali, comprese le procedure di backup e ripristino. Lasciare `IWA_COMPRESS_ORIGINALS=false`.
4. Verificare che il bucket sia dedicato all'ambiente. La conversione richiede un bucket senza versionamento e accesso alla relativa configurazione. Il timer deve poter eseguire Docker Compose senza privilegi aggiuntivi.

## Misure e anteprima

Dalla radice del checkout eseguire i seguenti comandi di sola lettura sui servizi.

```sh
python3 scripts/storage_maintenance.py development report
python3 scripts/storage_maintenance.py development preview
python3 scripts/storage_maintenance.py development preview-gzip
```

- `report` distingue filesystem del checkout, occupazione dei due volumi, byte originali univoci in PostgreSQL e dimensione dei payload elencati sotto `sha256/` in RustFS. La lista include anche eventuali oggetti in attesa di eliminazione. Le misure sono successive e possono divergere durante la raccolta. Un valore mancante appare come `null`. Su host con più dischi verificare anche la capacità dei filesystem dei dati.
- Il rapporto salva le osservazioni dei primi 15 minuti della giornata UTC in `.local/operations/storage/<ambiente>/samples.json` per 31 date. Calcola le differenze su 7 e 30 giornate intere solo con campioni continui, e l'autonomia solo con crescita netta positiva. Due osservazioni giornaliere consecutive sopra il 70% richiedono un riesame. La soglia non avvia cancellazioni.
- `preview` invoca `retention-cleanup --dry-run` su uno snapshot PostgreSQL in sola lettura, senza accesso a RustFS. `Protected` conta le versioni una sola volta, mentre `Reasons` ammette sovrapposizioni. `Eligible` comprende il lotto `Selected` e le versioni `Deferred`. `Oversized` segnala candidati con troppi dipendenti per un lotto. `OriginalBytes` considera solo gli oggetti che perdono tutti i riferimenti nel lotto. Lo spazio fisico recuperato va misurato a parte.
- `preview-gzip` e `preview-raw` leggono un lotto di oggetti e stimano il cambio dei payload. Per tutti i comandi di conversione proseguire con `--after <Next>` fino a `Done=true`. Ogni direzione e ogni nuova scansione cominciano senza cursore. Conservare il cursore dell'ultimo lotto completato. Gli oggetti aggiunti durante la scansione possono ordinarsi prima del cursore.

## Pulizia controllata

La politica predefinita resta di tre mesi di calendario dalla prima acquisizione UTC. La selezione protegge anche misure e fasi aperte, revisioni, proiezioni regionali, confronti diagnostici, conversioni sospese e dipendenze indirette. Se si accumulano protezioni permanenti, rivedere la capacità con chi gestisce i dati.

Solo dopo autorizzazione, confrontare l'anteprima con un singolo lotto.

```sh
scripts/compose-env.sh development exec -T admin /iwa retention-cleanup
```

Il comando ricalcola i candidati, seleziona fino a 500 versioni e prova a rimuovere fino a 1.000 oggetti in 15 minuti. Una transazione fallita non elimina oggetti. Dopo il commit, le eliminazioni rimaste in coda si possono riprovare. Un oggetto riacquisito viene conservato e il tentativo registrato come `cancelled`. Verificare conteggi, accesso alle evidenze protette, andamento della coda e spazio effettivo. Recuperare un originale scaduto richiede un ripristino coerente.

## Compressione e conversione

Dopo la verifica dei lettori, abilitare `IWA_COMPRESS_ORIGINALS=true` nel file privato dell'ambiente e applicare il cambiamento agli scrittori con la normale procedura di rilascio. HTML e JSON vengono compressi con gzip 6 solo se più piccoli. La chiave, la lunghezza logica e lo SHA-256 restano quelli originali. Controllare i tempi dei worker e i risultati API/MCP prima di convertire lo storico superstite.

```sh
python3 scripts/storage_maintenance.py development gzip
```

Ogni invocazione controlla lo spazio disponibile su entrambi i volumi, richiede almeno 512 MiB liberi per volume e considera fino a 250 oggetti o 64 MiB originali, oltre all'eventuale ripresa. Il limite è una protezione per singolo lotto. Prevedere anche WAL, copie temporanee, attività concorrenti e spazio per un ritorno al formato originale. Le scritture si fermano se un controllo fallisce.

Il registro privato PostgreSQL `storage_conversion_journal` contiene al massimo un originale in lavorazione. La conversione controlla la copia prima della sostituzione e rilegge l'oggetto prima della conferma. In caso di interruzione ripetere la stessa direzione dall'ultimo cursore confermato. Se il contenuto è corrotto o la codifica è sconosciuta, interrompere il lavoro, conservare il registro e verificare la copia di sicurezza. Evitare modifiche dirette al volume.

Per fermare la compressione, disabilitare le scritture compresse mantenendo i lettori aggiornati. Prima di tornare a un'immagine che legge solo originali grezzi, risolvere eventuali conversioni pendenti, sospendere le scritture e il timer, verificare spazio sufficiente e percorrere tutti i lotti in direzione `raw`. Ripetere `preview-raw` sull'intero archivio. Richiedere zero conversioni residue, registro vuoto, coda delle eliminazioni riconciliata e verifica degli hash prima del cambio di immagine.

## Timer facoltativo

I file [service](../../deploy/iwa-retention@.service) e [timer](../../deploy/iwa-retention@.timer) sono unità systemd utente. Copiarli in `~/.config/systemd/user/` e impostare `IWA_STORAGE_SCRIPT` in `~/.config/iwa/storage.env` con il percorso assoluto di `scripts/storage_maintenance.py`. Verificare che il gestore utente resti attivo alla chiusura della sessione. Dopo autorizzazione, ricaricare le unità e abilitare soltanto l'istanza prevista.

```sh
systemctl --user daemon-reload
systemctl --user enable --now iwa-retention@development.timer
systemctl --user list-timers iwa-retention@development.timer
```

A mezzanotte UTC il timer esegue il rapporto e poi `cleanup`, che verifica la disponibilità dell'anteprima e avvia fino a quattro lotti, rilasciando il blocco tra loro. Non avvia lotti aggiuntivi dopo quattro minuti. Una seconda esecuzione concorrente viene rifiutata. Un errore rende l'unità non riuscita. Non viene recuperata automaticamente una notte saltata.

Verificare due cicli nel journal utente. Eseguire `python3 scripts/storage_maintenance.py development check` da un controllo indipendente. L'esito è negativo se manca una pulizia gestita dallo script nelle ultime 26 ore. Per sospendere le prossime esecuzioni usare `systemctl --user disable --now iwa-retention@development.timer` e verificare separatamente l'eventuale servizio in corso. Dopo 7 e 30 giorni confrontare occupazione, byte introdotti, byte scaduti e coda. Evitare di sommare il beneficio della compressione a quello dell'eliminazione sugli stessi oggetti.
