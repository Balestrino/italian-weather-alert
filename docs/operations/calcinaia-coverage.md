# Matrice di copertura di Calcinaia

Audit e adozione del 4 ottobre 2026, ISTAT `050004`, task 31.1 e 31.3 del
[servizio Toscana](../../openspec/changes/define-toscana-alert-service/tasks.md).
La matrice distingue discovery, acquisizione, interpretazione, confronto e
accettazione. Il [coverage tracker](../coverage.md#region-09) conserva lo stato
pubblico: fonte municipale e prodotti CFR ancora `pending`.

## Perimetro e metodo

La verifica legge la configurazione e gli intervalli effettivi del development,
attraversa le tre sezioni dichiarate e confronta separatamente l'elenco generale
`/novita`. La finestra recente usa le **date delle schede nell'elenco**, dal
4 settembre al 4 ottobre 2026; non rappresenta la validità dei provvedimenti.
Sono distinti gli URL scoperti, quelli con un originale conservato e quelli con
un'interpretazione disponibile nelle interfacce.

Le quattro pagine di ricerca documentale API appartengono alla stessa vista
salvata. Il confronto con PostgreSQL legge versioni, acquisizioni, risorse e
tentativi; non scarica nuovamente gli oggetti dallo storage e non ne certifica
l'integrità. Le verifiche API/MCP già concluse nella
[campagna osservativa](observational-trial.md) restano evidenze precedenti,
senza presentarle come nuovi confronti MCP di questo audit.

## Matrice corrente

| Canale o ambito | Osservazione confermata | Limite e criterio di chiusura |
| --- | --- | --- |
| [Notizie](https://www.comune.calcinaia.pi.it/tipi-di-notizia/notizie) | Dieci pagine attraversate; 234 URL di avvisi | Il confronto copre gli elenchi osservati, non tutte le pubblicazioni del Comune |
| [Avvisi](https://www.comune.calcinaia.pi.it/tipi-di-notizia/avvisi) | Tre pagine attraversate; 49 URL | Conservare controlli indipendenti della sezione e paginazione |
| [Comunicati](https://www.comune.calcinaia.pi.it/tipi-di-notizia/comunicati) | Una pagina attraversata; tre URL | Un elenco breve non dimostra assenza di altri canali |
| [Elenco generale](https://www.comune.calcinaia.pi.it/novita) | 91 pagine e 1.085 URL; 799 non presenti nelle tre sezioni. Nessuno dei 799 ha una data di elenco nella finestra recente; nessuna data di scheda mancante nel confronto | Discovery storica più ampia distinta dal recupero iniziale di 30 giorni. Non inferire copertura storica completa |
| Discovery e originali municipali | I 286 URL delle tre sezioni sono tutti nel tracker. I 57 avvisi della finestra recente hanno un originale completo. Gli otto URL senza originale conservato sono datati maggio–luglio, fuori dalla finestra iniziale e senza eccezioni di riferimento esplicito o misura protetta nel tracker | L'assenza degli otto originali non è un'omissione dimostrata nella finestra recente. Nuovi riferimenti espliciti o misure irrisolte richiedono recupero indipendente |
| Allegati municipali | Nessun riferimento obbligatorio mancante nelle ultime versioni ispezionate; 64 riferimenti ad allegati censiti | Completezza delle risorse registrate distinta dalla scoperta di atti non collegati, dal readback degli oggetti e dall'accuratezza OCR delle ordinanze scansionate |
| Interpretazione della finestra recente | Nella stessa vista API, 43 dei 57 avvisi sono `supported`; 14 sono `not_processed`. Per questi ultimi, tredici job di classificazione sono falliti per citazione non valida e uno conserva un risultato indeterminato per contenuto richiesto incompleto | Correggere la causa dai request/response conservati, senza accettare parafrasi o marcare a mano le notizie come irrilevanti. Verificare nuove esecuzioni ordinarie e proiezioni. Un job riuscito non basta; i casi 14/14 già revisionati non certificano tutto il corpus |
| [Cittadino Informato](https://cittadinoinformato.it/calcinaia/) | Referral municipale e identità API nuovamente osservati. L'elenco API delimitato dalla data di visualizzazione dal 4 settembre restituisce 36 comunicazioni su una pagina. Il successivo seguito 31.3 registra e abilita una sorgente distinta in development: preview e due controlli ordinari completi, 16 PDF necessari riletti con hash, raccolta 600/1.800 secondi e confronti ogni minuto | Le prime 50 ricevute restano diagnostiche: 24 riscontri mancanti e 26 non comparabilità. Errori di citazione dell'interpretazione ordinaria rimangono rifiutati; atti/edizioni e metadati CFR mancanti non sono inferiti. Il filtro di visualizzazione non prova copertura per data di pubblicazione o validità. La motivazione storica di esclusione per termini di riuso nella configurazione primaria è superata dal piano 26.2, ma non da un'attivazione automatica |
| Albo e atti richiamati | Dal 23 ottobre una fonte separata `calcinaia-albo` recupera solo gli atti citati dagli avvisi pertinenti ([atti richiamati](referenced-acts.md)); l'albo non è raccolto come canale di allerta | Esiti `ambiguous` o `not_found` restano registrati senza scelte; riferimenti di avvisi non riproiettati non sono ancora risolti |
| Date e aggiornamenti | Il conflitto settembre/agosto dell'avviso del 9 settembre è chiarito dall'ordinanza 38/2026 recuperata dall'albo: misure condizionali dal 10 settembre alle 00:00 ([CLN-042](../territori/09-toscana/comuni/050004-calcinaia.md#cln-042--atti-citati-recuperati-e-validità-chiarita)) | Il monitoraggio del 21 agosto resta indeterminato: tre ordinanze compatibili nella finestra. Le date di pagina o del CFR non correggono i campi |
| Prodotti CFR per Calcinaia/A4 | Pipeline e casi conservati verificati nei rispettivi perimetri; dossier di accettazione revisionati | Casi positivi reali di vigilanza e bollettino operativo reale di monitoraggio restano condizioni dei dossier. Una nuova verifica degli elenchi comunali non le chiude |

Le date degli elenchi e i conteggi sono osservazioni di questo audit. Le
classificazioni `supported` indicano un risultato validato disponibile, non una
nuova revisione semantica di ciascun documento o un'accettazione della fonte.
L'ispezione runtime/readiness passa; produzione e abilitazione pubblica ordinaria
restano ferme. Cadenza e soglia di ritardo vanno lette dagli **intervalli effettivi**,
non soltanto dai valori iniziali della configurazione.

## Diagnosi delle interpretazioni pendenti — 22 ottobre 2026

Seguito del task 31.2 in sola lettura sul development: PostgreSQL, risposte non
valide conservate e una vista API salvata. La matrice sopra resta l'audit del
4 ottobre.

| Perimetro | Esito API attuale | Note |
| --- | --- | --- |
| Finestra 4 settembre–4 ottobre | 52 su 54 `supported` | Uno `not_processed`: citazione parafrasata, rifiuto corretto. Uno `failed`: regressione descritta sotto |
| Ultimi 30 giorni | 65 su 67 `supported` | L'allerta del 7–8 ottobre (regressione) e un avviso di lavori non meteo classificato pertinente |
| Piattaforma | 57 su 61 `supported` | Due estrazioni rifiutate su un'ordinanza non meteo, un risultato parziale e l'elenco API |

Tredici dei quattordici avvisi del 4 ottobre hanno ora una classificazione valida
sull'ultima versione. Le cause attuali sono riferimenti, predicati o citazioni non
sostenuti nelle risposte del modello locale primario: sono rifiutati correttamente
e non vengono riparati. Ogni risposta conservata è stata rieseguita con il parser
reale. Due difetti del software sono corretti con test sintetici positivi e
negativi: le forme positive di `vietare` ora sostengono un divieto (configurazione
di estrazione `v29`) e l'etichetta diagnostica non attribuisce più il fallimento a
citazioni accettate dalla normalizzazione.

**Regressione dello stato documento.** Tre avvisi meteo (9 settembre, 21 agosto,
7–8 ottobre) avevano estrazioni valide su versioni precedenti. Le nuove versioni,
che cambiano solo il template e hanno lo stesso testo di interpretazione, sono state
rielaborate con un'altra configurazione e sono fallite. Le misure della versione
precedente sono rimaste pubblicate, ma l'API del documento presentava l'ultima
versione come `failed`. Dal 22 ottobre la change
`carry-forward-equivalent-interpretations`, adottata in development insieme alla
`v29`, presenta per queste versioni l'interpretazione equivalente precedente con
provenienza e limiti espliciti ([dettagli](equivalent-interpretations.md)). Dopo
l'adozione risultano supportati 53 avvisi su 54 nella finestra del 4 ottobre e 66 su
67 negli ultimi 30 giorni. La rielaborazione delimitata e il confronto API/MCP sono
completati (CLN-038), con la correzione della persistenza delle misure
completamente determinate. Dettagli in CLN-036, CLN-037 e CLN-038 della
[guida di Calcinaia](../territori/09-toscana/comuni/050004-calcinaia.md); evidenze
private `quotation-diagnosis-20261022` e `carry-forward-20261022`.

## Lavoro successivo e prove richieste

### Seguito della verifica di novembre — 20 dicembre 2026

[CLN-054](../territori/09-toscana/comuni/050004-calcinaia.md#cln-054--allerta-del-19-novembre-e-classificazione-dei-rilanci-comunali)
corregge l’esclusione del 19 novembre in development. La rilettura dei
dieci documenti della finestra di CLN-049 usa per ciascuno la versione e
il run indicati oggi dall’API. Le versioni possono essere cambiate dal
primo controllo. Tutti i documenti del campione hanno una classificazione
positiva e un’estrazione completata senza provvedimenti locali.

Per ripetere il controllo confrontare `version_id`, `interpretation_run_id`
e il motivo in `quality.interpretation` con i risultati persistiti e il
numero di misure. `measures_extracted` indica la conclusione della fase
anche quando l’elenco è vuoto. Usare `known_at` per verificare la lettura
storica. I rischi e gli orari del rilancio richiedono un controllo distinto
sull’emissione CFR di riferimento. [TOS-026](../territori/09-toscana/README.md#tos-026--rischi-e-orari-nei-rilanci-di-calcinaia)
aggiorna il confronto dell’11, 12 e 19 novembre. I casi storici fuori
finestra rimangono separati.

### Verifica delle allerte — 28 novembre 2026

Il controllo CLN-049 in development confronta le schede datate delle tre
sezioni comunali (10 pagine Notizie, 3 Avvisi, 1 Comunicati) e 7 pagine
dell’elenco generale fino a oltre il 29 ottobre. Le tre sezioni restituiscono
283 URL distinti. La finestra 29 ottobre–28 novembre comprende 75 URL
distinti, tutti con una versione registrata come completa. L’albo e
l’archivio generale antecedente alla finestra restano fuori dal confronto.

| Perimetro | Esito osservato |
| --- | --- |
| Dieci allerte meteo recenti | Tutte acquisite. Nove estrazioni riuscite senza fatti strutturati di rischio e validità attribuiti all’avviso comunale. L’allerta del 19 novembre è stata classificata erroneamente come irrilevante senza estrazione, sebbene il dettaglio API riporti `supported`. |
| Misure collegate | La chiusura per allagamento del sottopasso di via Maremmana è estratta con il luogo corretto e validità indeterminata. La revoca dell’ordinanza per l’incendio a Gello del 29 ottobre ha un’estrazione rifiutata dalla validazione delle evidenze. |
| Avvisi più vecchi nelle tre sezioni | Tra i 18 avvisi meteo, aggiornamenti e misure individuati prima della finestra recente, dieci risultano `not_processed` nel dettaglio API. In tre di questi casi la versione registrata dal collector differisce da quella scelta dall’API e ha un proprio risultato, due con errore di provider e uno con estrazione riuscita. |
| Cittadino Informato | Tutti i 108 avvisi della finestra di visualizzazione configurata dal 4 settembre sono presenti nel registro. Le otto allerte o misure individuate per titolo hanno un’estrazione riuscita. Il controllo usa la data di visualizzazione. |

Il 19 novembre la proiezione della criticità CFR conserva per A4 il giallo
per reticolo minore dalle 00:00 alle 23:59 e per vento dalle 08:00 alle 23:59,
come nell’avviso del Comune. Per il 25–26 novembre conserva le due scadenze
distinte del 26 novembre, alle 06:00 per i temporali e alle 16:00 per il
reticolo minore. Per l’11 novembre, l’avviso associa anche il rischio sul
reticolo minore ai temporali del pomeriggio, mentre la proiezione conserva il
giallo per il reticolo minore fino alle 12:00. Per il 12 novembre l’avviso
indica giallo per il reticolo minore dalle 09:00 alle 23:59, mentre la
proiezione consultata colloca il giallo sui temporali. Le due divergenze
richiedono confronto con le edizioni originali del CFR.

I risultati derivano dai metadati e dagli esiti persistiti. Il controllo non
ha riletto gli oggetti conservati né ripetuto l’inferenza. Dettagli nel
registro privato `audit-20261128`.

**Seguito PDF e interpretazione — 24 ottobre 2026:**
[CLN-048](../territori/09-toscana/comuni/050004-calcinaia.md#cln-048--pdf-verificati-dopo-la-preview-e-merge-degli-ambiti-incerti)
verifica le risorse complete dei sei casi prioritari e ammette soltanto una
verifica successiva alla preview per recuperare i PDF obbligatori omessi.
Il risultato fallito rimasto viene preservato, diagnosticato e rielaborato in
modo delimitato: v30 corregge il rifiuto del documento dovuto a luogo ignoto
accanto a luogo specifico, conservando gli ambiti senza deduzioni. Ora API/MCP
development concordano su **68 supportati e 221 storici non elaborati su 289**;
tutti i 21 casi prioritari hanno un esito disponibile. Sono conservati quattro
linking irrisolti, soggetti ampi e incertezze di luogo/validità. La prova offline
su sette finestre conservate mantiene i risultati precedenti; lo storico prima
della rielaborazione è invariato. Il worker resta singolo, i controlli delle fonti
sono preservati e l'accettazione rimane pending. Evidenze private
`preview-pdf-recovery-20261024`.

**Correzione della preview e adozione — 24 ottobre 2026:** il seguito
[CLN-047](../territori/09-toscana/comuni/050004-calcinaia.md#cln-047--preview-coerente-e-versioni-ordinarie-nuovamente-visibili)
spiega che i 243 avvisi non elaborati di CLN-046 sono copie della vecchia preview,
senza job. La preview ora conserva le stesse date e risorse del controllo
ordinario; la selezione pubblica recupera solo corrispondenze esatte delle risorse
verificate sotto la revisione attiva. Dopo test e replay in sola lettura,
public/admin development presentano **61 avvisi supportati su 289**, con 228
non elaborati e 14 pagine di elenco separate. Dei 21 casi prioritari, 15
recuperano il risultato ordinario (12 recenti e tre più vecchi); sei rimangono
pendenti perché nella preview manca un PDF della versione ordinaria. Gli altri
222 sono storici fuori dalla finestra recente senza misure irrisolte osservate.
API/MCP coincidono sui listener effettivi, con misure e confini storici verificati
invariati. Nessuna chiamata al modello o rielaborazione; worker, dipendenze e
controlli delle fonti conservati. Accettazione e validità delle misure restano
pendenti nei propri perimetri. Evidenze private `preview-consistency-20261024`.

**Verifica di avanzamento — 24 ottobre 2026:** CLN-046 della
[guida comunale](../territori/09-toscana/comuni/050004-calcinaia.md#cln-046--progresso-ordinario-sulla-revisione-2-e-residuo-da-elaborare)
registra raccolta regolare sulla revisione 2 e nuove elaborazioni riuscite dopo
la regressione superata. La vista API corrente contiene 46 avvisi municipali
supportati su 289 (243 non elaborati), più 14 pagine di elenco separate;
la piattaforma ha 60 documenti supportati su 64. Non è la finestra del 4 ottobre.
Restano inoltre 81 job OCR storici non archiviati, rinviati per
`provider_scope_held`, e un nuovo linking non risolto. Il controllo è in sola
lettura e non conclude osservazione o accettazione; i dettagli restano privati
in `calcinaia-progress-20261024`.

1. **Interpretazioni pendenti — 31.2.** Conservare l'elenco esatto delle versioni
   e i tentativi falliti. Separare cambi di presentazione, citazioni inventate,
   contenuti OCR incompleti e input equivalenti. Applicare soltanto correzioni
   verificate con casi positivi/negativi redistribuibili; rielaborare in modo
   delimitato. Controllare pertinenza, evidenze e risultati pubblici ordinari,
   mantenendo precedenti fallimenti e confini storici.
2. **Canale aggiuntivo continuativo — 31.3 conclusa.** Il perimetro Calcinaia
   separato dalla primaria è attivo nel development ordinario dopo preview,
   dipendenze e due controlli riusciti. Continuare a verificare controparti,
   versioni, ricevute e interpretazioni secondo la [procedura](cittadino-informato.md#adozione-ordinaria-verificata--4-ottobre-2026). Un passaggio più stretto che evita un PDF necessario non
   chiude il perimetro fallito. Nessun candidato senza primaria diventa misura
   confermata; indisponibilità, non comparabilità e conflitto restano distinti.
3. **Atti e tempi — 31.4 conclusa.** Riferimenti espliciti censiti, atti citati
   recuperati dall'albo in un perimetro revisionato e validità chiarite solo dalla
   clausola dispositiva dell'atto ([atti richiamati](referenced-acts.md)). Restano
   registrati esiti ambigui e conflitti; nessuna revoca o validità attuale è
   dedotta dall'età del documento.
4. **Accettazione — 31.5.** Rivalutare i dossier sul perimetro effettivamente
   collaudato, con le nuove esecuzioni e gli originali. Registrare separatamente
   accettazione e revisione del relativo report; se restano limitazioni,
   dichiarare copertura parziale. Il successo di Calcinaia non accetta i CFR.

I sei task infrastrutturali/di rilascio già aperti restano nello
[stato Toscana](toscana-readiness.md). L'operatore ha richiesto in questa sessione
di **rinviare backup e ripristino**: la richiesta non li completa, non li elimina
dai requisiti di produzione e non autorizza a dichiarare raggiunti RPO/RTO.
La preparazione di un rilascio deve anche verificare capacità disponibile,
telemetria, percorso SMTP, staging e digest approvato prima dell'avvio.

## Evidenze e manutenzione

Configurazione live, inventari, HTML degli elenchi, risposte API, errori,
diagnostica e manifest di integrità restano nell'archivio privato territoriale,
riferimento `CLN-COVERAGE-20261004`. La presente matrice pubblica conclusioni e
limiti, senza copie dei contenuti o dettagli di accesso. Nessuna configurazione,
fonte, job o stato di accettazione è stato modificato dall'audit 31.1. Il seguito
31.3 attiva soltanto la sorgente piattaforma selezionata nel development;
configurazione e verifiche restano private in `CIN-CONTINUOUS-20261004`.

Ripetere il confronto dopo cambi di sezioni/configurazione o nuove evidenze.
Registrare data, ambiente, revisione attiva, intervalli effettivi, inizio/fine
dell'osservazione, finestre di pubblicazione e visualizzazione, pagine percorse,
confronti con originali/allegati, esiti delle interpretazioni e lacune ancora
aperte. Conservare l'audit precedente; aggiornare guida, registro datato,
specifica/checklist e coverage soltanto per ciò che le nuove prove stabiliscono.
