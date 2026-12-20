---
tipo: "comune"
codice_regione: "09"
codice_istat: "050004"
ultima_revisione: "2026-12-20"
---

# Calcinaia

## Identità e ambito

Comune di Calcinaia, provincia di Pisa, ISTAT `050004`. Fonte IWA: `calcinaia-municipal`. Collegamenti: [Toscana](../README.md), [stato pubblico documentato](../../../coverage.md#region-09). La scheda descrive il perimetro di ricerca, senza certificare completezza o attivazione.

## Mappa delle fonti

| Fonte | Ruolo | Riferimento e limiti |
| --- | --- | --- |
| Sito comunale | Primaria | [Notizie](https://www.comune.calcinaia.pi.it/tipi-di-notizia/notizie), [Avvisi](https://www.comune.calcinaia.pi.it/tipi-di-notizia/avvisi), [Comunicati](https://www.comune.calcinaia.pi.it/tipi-di-notizia/comunicati); sezioni da verificare nella configurazione |
| Cittadino Informato | Canale riconosciuto dal Comune; acquisizione/discovery aggiuntiva con verifica primaria nel piano IWA | [Pagina Calcinaia](https://cittadinoinformato.it/calcinaia/), collegata dalla homepage comunale; riconoscimento verificato il 2026-10-03; acquisizione e verificatore implementati, percorso development verificato da CLN-015, adozione programmata verificata da CLN-029 nel solo development |
| Albo pretorio | Atti di supporto | Cercare gli atti citati nelle notizie primarie; il riferimento al singolo atto va verificato |

La mappa consolida la [specifica di acquisizione](../../../../openspec/changes/define-toscana-alert-service/specs/official-source-ingestion/spec.md). La sezione Notizie è stata consultata il 2026-10-02; ciò non verifica tutte le altre sezioni o i canali secondari.

Cittadino Informato, già previsto come sentinella di confronto, è incluso dalla
decisione CLN-010 come canale aggiuntivo di acquisizione/discovery con verifica
primaria. Il piano è ora seguito dall’attivazione periodica in development documentata da CLN-029. CLN-008 distingue il ruolo
documentato dall'acquisizione configurata: verificare una fonte/sezione dedicata
e ricevute recenti prima di dichiarare il confronto automatico operativo. La
limitazione storica CLN-008 rinviava l’acquisizione alla revisione delle condizioni
di riuso. CLN-012 supera quel prerequisito documentale; CLN-013/CLN-014 registrano
il codice e i collaudi successivi; CLN-015 verifica il percorso delimitato in
development con dati dedicati.

CLN-009 conferma il riconoscimento istituzionale del canale di Calcinaia: il
Comune lo collega e lo raccomanda, mentre Regione e ANCI documentano il servizio.
Il ruolo secondario assegnato dalla specifica IWA descrive la gerarchia di
acquisizione; non è un giudizio di mancata ufficialità. Provenienza riconosciuta,
affidabilità tecnica misurata e condizioni di acquisizione/riuso sono verifiche
distinte. Attribuire ogni comunicazione al suo emittente e conservare il prodotto
CFR originario per livelli regionali; non trasferire l'autorevolezza a tutti i
contenuti del dominio o dedurre assenza di avvisi da un elenco vuoto.

## Guida operativa

Per confrontare le misure di Cittadino Informato usare il sito comunale
`calcinaia-municipal` come fonte primaria. L’albo serve solo per gli atti
citati. CLN-051 corregge la selezione descritta in CLN-050. Distinguere
`primary_source_ambiguous` (più fonti primarie) da `counterpart_ambiguous`
(più documenti candidati della stessa fonte).

CLN-052 limita gli abbinamenti agli articoli nel perimetro configurato.
Confrontare il titolo completo con l’unico H1, il contenuto integrale
dell’avviso e le risorse comuni. Gli elenchi e i rimandi ad altre notizie
possono ripetere lo stesso titolo. Se più articoli restano compatibili,
conservare l’ambiguità anche quando uno è più recente.

Per i rilanci con orari espliciti, leggere il
[confronto automatico](../../../operations/cittadino-informato.md#confronto-tra-avviso-comunale-e-criticità-cfr)
sulla fonte candidata `calcinaia-municipal` (CLN-055). Verificare il
sommario separatamente dalla descrizione. Una singola notizia può avere
più finestre ed esiti diversi.

Per un avviso meteo, verificare il motivo della classificazione, il
passaggio citato e l’esito dell’estrazione della versione mostrata dall’API.
CLN-054 aggiorna il caso del 19 novembre in CLN-049. Un rilancio può
essere pertinente senza contenere un provvedimento comunale. Confrontare
separatamente i rischi con le singole emissioni CFR (TOS-026).

CLN-053 distingue l’abbinamento dell’articolo dalla verifica della misura.
Controllare prima completezza e classificazione, poi le estrazioni sui due
canali. Per le misure compatibili verificare numero e data dell’ordinanza.
Una citazione ripetuta può documentare la chiusura senza provare l’edizione
dell’atto. Consultare i [motivi nelle ricevute](../../../operations/cittadino-informato.md#raccolta-e-confronti-continuativi--task-313).

CLN-049 verifica le pubblicazioni recenti nel development. Tutte le dieci
allerte meteo individuate dal 29 ottobre al 28 novembre sono acquisite. Quella
del 19 novembre è stata classificata erroneamente come irrilevante. Nel
dettaglio API, `supported` comprende anche `classified_not_relevant`;
controllare il motivo della classificazione e i fatti persistiti prima di
usare il conteggio come misura di accuratezza. Per i rilanci regionali
confrontare rischio e orari con le singole emissioni CFR per A4. La
[matrice aggiornata](../../../operations/calcinaia-coverage.md#verifica-delle-allerte--28-novembre-2026)
distingue gli esiti recenti dalle lacune degli avvisi più vecchi.

CLN-048 completa il seguito dei sei casi prioritari con PDF. Una verifica
completa successiva alla preview può ora fornire il PDF obbligatorio omesso,
se originale, emittente, revisione e data d'elenco coincidono nei perimetri
verificati. Il risultato ordinario resta quello effettivo, anche quando fallisce.
L'ultimo errore di estrazione è stato rielaborato dopo la correzione del merge
v30: un luogo ignoto e uno sostenuto dalle evidenze restano ambiti separati,
senza assegnare un luogo per deduzione. In development risultano **68 avvisi
supportati su 289** e 221 storici non elaborati; tutti i 21 casi prioritari hanno
un esito disponibile. Restano relazioni irrisolte, soggetti ampi e incertezze di
luogo/validità: il conteggio delle righe proiettate non certifica altrettanti
provvedimenti distinti né chiude l'accettazione della fonte.

CLN-047 corregge preview e selezione delle versioni in development. Le nuove
preview conservano date d'elenco e PDF come i controlli ordinari. La ricerca,
il dettaglio e la copertura scelgono la versione ordinaria verificata quando
una copia tecnica della vecchia preview coincide nelle risorse e omette soltanto
la data d'elenco. I risultati supportati passano da 46 a 61 su 289, senza nuove
interpretazioni. Dei 21 avvisi prioritari, 15 hanno così un esito disponibile;
sei restano non elaborati perché la preview omette un PDF presente nella
versione ordinaria. Non considerarli equivalenti né attribuire questo residuo
al modello prima di verificare il percorso completo delle risorse. Gli altri
222 avvisi non elaborati sono storici fuori dalla finestra recente, senza misure
irrisolte nel tracker osservato. Accettazione e validità delle misure restano
distinte da questi conteggi.

CLN-046 verifica la prosecuzione sulla revisione 2: raccolta regolare e nuovi
risultati ordinari riusciti, ma interpretazione ancora parziale. Nell'API del
24 ottobre sono supportati 46 avvisi comunali su 289 e 60 documenti della
piattaforma su 64. Separare gli avvisi non elaborati dopo la preview dal residuo
OCR storico rinviato per `provider_scope_held`; il contratto superato non chiude
l'osservazione né l'accettazione della fonte.

CLN-036 chiude la diagnosi delle interpretazioni pendenti del 4 ottobre: 13 dei
14 avvisi hanno ora una classificazione valida sull'ultima versione; resta una
citazione parafrasata, correttamente rifiutata. I fallimenti attuali sono di
estrazione, con il modello locale del development. Prima di correggere un
fallimento, rieseguire la risposta conservata con il parser reale: l'etichetta
diagnostica `normalization` registrata prima del 22 ottobre può nascondere la
causa effettiva. Dal 22 ottobre (CLN-037), una nuova versione che cambia solo il
template ed è fallita o in attesa con un'altra configurazione mostra nell'API
l'interpretazione valida della versione equivalente precedente. La risposta
indica la versione d'origine e l'esito proprio della nuova versione. Leggere
quei limiti prima di trattare il documento come interpretato di recente.

CLN-032 registra un nuovo ciclo di URL rinominati: dal 14 ottobre il controllo
ordinario risultava fallito per tre notizie diventate 404 dopo la correzione
dell'indirizzo, pur acquisendo le pubblicazioni nuove. Dopo la revisione
documentata e le tre disposizioni esatte, il controllo successivo è completo.
Quando una fonte resta in `source_http_error` con elenchi e documenti ancora
acquisiti, controllare prima i target indisponibili senza disposizione.

CLN-031 registra il seguito delle correzioni: la disposizione revisionata
dell'URL obsoleto consente nuovamente un controllo ordinario completo. I PDF
sovradimensionati ricevono un solo tentativo a 72 DPI in scala di grigi, con
identità di rendering distinta; le due copie prima illeggibili completano OCR.
Il parser conserva l'apertura COC come inizio, senza ricavare una fine dal
collegamento all'inizio dell'allerta. La nuova estrazione/proiezione registra
il 7 ottobre alle 17.00 Europe/Rome con anno attribuito alla pubblicazione e fine
ignota. La finestra iniziale e quella finale hanno tutte classificazioni valide;
API/MCP e storico preservano le interpretazioni precedenti.

CLN-030 aggiorna il controllo al 7 ottobre: l'avviso meteo corrente è acquisito
ed estratto, ma la decorrenza del COC rimane indeterminata nella proiezione.
Un target storico con URL ora 404 mantiene il controllo complessivo fallito,
anche se il nuovo URL è acquisito. Separare l'esito del controllo dalla presenza
dei singoli avvisi e seguire la procedura di revisione prima di escludere target.
La piattaforma è aggiornata nella finestra selezionata, con interpretazioni e
riscontri ancora incompleti; vedere CIN-015 nelle note della piattaforma.

CLN-029 verifica configurazione attiva e confronti periodici di Cittadino
Informato nel development ordinario: 36 avvisi nella finestra di visualizzazione
selezionata dal 4 settembre, rischi oggi/domani e 16 PDF comunali collegati.
Raccolta ogni 600 secondi e confronti ogni minuto; ricevute diagnostiche e
interpretazioni fallite restano esplicite. L'accettazione è ancora pending.


CLN-027 aggiunge la [matrice di copertura corrente](../../../operations/calcinaia-coverage.md):
il confronto live trova tutti gli avvisi della finestra recente acquisiti, ma
quattordici ancora senza interpretazione disponibile nella vista API. Tredici
fallimenti di citazione e un risultato indeterminato restano distinti dal
contratto revisionato 14/14 di CLN-025. Consultare configurazione, intervalli
effettivi, ultimi originali e risultati; il successo del campione non chiude
la completezza semantica della finestra o la raccolta continuativa della piattaforma.

CLN-025 verifica la correzione sul worker ordinario e la chiusura osservativa
9.3: quattro ambiti indipendenti, riapertura ed eccezioni conservate, regression
pass con stesso contratto e audit immutabile. I fallimenti CLN-022/CLN-024 restano
storici. CLN-026 verifica la revisione 10.1 e i gate; accettazione e
completezza oltre il perimetro dichiarato restano distinte.

Il recupero provider del 2026-10-04 verifica nuovamente OCR remoto e una pipeline
ordinaria di Calcinaia, dopo ripresa controllata del blocco credenziale. Una
citazione non valida rimane rifiutata e conservata. CLN-019 distingue questo
recupero dall'accettazione della fonte e dal completamento della regressione.

La vista API/MCP di situazione presenta ora `processed_data` e
`source_summaries` (CLN-018): conclusioni e fatti separati dalle sintesi
Regione/CFR, Comune e Cittadino Informato. Le misure documentate con validità
`undetermined` non sono confermate in vigore; il verde regionale non risolve le
date comunali. Un canale `not_collected` indica assenza di dati pubblicabili nella
vista, non assenza di avvisi. Documenti, ricevute e qualità dettagliata restano
negli endpoint dedicati. Vedere [contratto](../../../backend/public-api-mcp.md#situation-response).


Confrontare le sezioni configurate e la paginazione: un elenco generale non dimostra l'esaustività degli elenchi tematici. Distinguere data di pubblicazione, aggiornamento della pagina e validità di una misura. Acquisire e interpretare gli atti necessari prima di determinare durata o cessazione di chiusure.

Per documenti 404/410 usare la [procedura di recupero](../../../operations/acquisition-recovery.md): assenza dagli elenchi completamente traversati, riferimenti e misure ancora aperte vanno verificati prima di una esclusione. Conservare lo storico; un'assenza non prova revoca né equivalenza a un altro URL.

Nel ricontrollo del 2026-10-02 è stato seguito il percorso programmato del collector, confrontando esito del controllo, target verificati e presenza degli oggetti originali conservati. La verifica è limitata alle sezioni e alla finestra della configurazione effettiva; risultati e configurazione per ambiente sono nell'archivio privato. Vedere CLN-003.

La situazione API combina fonti comunali e prodotti regionali ammessi alla
pubblicazione. Verificare la copertura di ciascuna fonte: `pending` con controlli
recenti non equivale ad assenza di allerte. Confrontare separatamente originali,
fatti regionali, provvedimenti locali e abilitazione pubblica; una classificazione
o estrazione riuscita non dimostra che un provvedimento sia consolidato nel
dominio. CLN-004 e [TOS-005](../README.md#tos-005--situazione-pubblica-vuota-e-livelli-non-determinati-hanno-cause-distinte)
descrivono questi criteri, senza cambiare l'accettazione della fonte.

La [pubblicazione manuale in development](../../../operations/development-publication.md) consente di scegliere singoli
comuni per la consultazione API/MCP, includendo i prodotti regionali applicabili.
La scelta è revocabile e distinta dalla raccolta e dall’accettazione delle fonti.
Gli stati pendenti e i livelli non verificati restano espliciti; staging e produzione
mantengono i requisiti della specifica. Vedere CLN-006.

## Regole ed eccezioni

Consultare le [note della piattaforma](../../../fonti/piattaforme/cittadino-informato.md)
prima del nuovo flusso: il task 26.2 ora richiede un sistema funzionante di verifica
multipla Regione/CFR–Comune–piattaforma, senza un gate di ottenimento licenze, accordi
o documentazione della base giuridica. Mantenere controlli comunali
indipendenti per gli avvisi assenti dalla piattaforma; confrontare con il CFR soltanto
le affermazioni regionali comparabili, senza richiedere un'allerta regionale per ogni
provvedimento locale. I task 26.2–26.6 sono completati nei rispettivi perimetri delimitati,
con il coverage tracker invariato.

La [revisione preliminare del canale](../../../fonti/piattaforme/cittadino-informato-review.md)
identifica l'indice REST e i limiti delle date del contenitore WordPress. Il
trattamento dei visitatori dichiarato da ANCI Toscana non risolve i diritti sul
flusso IWA. Il precedente criterio documentale è superato da CLN-012; occorrono
ricevute persistenti con fonti/versioni, tempi, campi ed esiti distinti. CLN-013
verifica le route API, i limiti e la persistenza dell’acquisizione; CLN-014 aggiunge
ricevute e proiezione primaria con prove sintetiche. CLN-015 aggiunge il
percorso development delimitato; cadenza operativa e valutazione estesa restano
da collaudare. Il CFR può essere
non applicabile a una misura locale; non è richiesto un accordo unanime di tre canali.

| ID | Ambito | Regola corrente | Stato dell'intervento |
| --- | --- | --- | --- |
| CLN-001 | Gerarchia delle fonti | Sito comunale primario; Cittadino Informato come confronto; albo per atti citati | Regola di progetto documentata; verifiche di copertura separate |
| CLN-002 | Target 404/410 | Esclusione solo con decisione motivata per fonte/configurazione/URL; rediscovery ripristina il controllo | Procedura e codice presenti; applicata ai singoli target revisionati fino a CLN-032; ogni nuovo 404 richiede ancora una decisione manuale |

## Problemi aperti

Il Comune corregge spesso l'indirizzo delle notizie dopo la pubblicazione: il
vecchio URL diventa 404 e, finché non riceve una disposizione revisionata,
mantiene fallito l'intero controllo (CLN-002, CLN-030, CLN-032). L'esito della
fonte segnala quindi un ritardo anche quando le nuove pubblicazioni sono
acquisite. Un trattamento distinto di questi target richiede una modifica
specificata e collaudata; la sostituzione automatica di un URL con un altro non
è ammessa senza verifica. La change
[handle-withdrawn-unavailable-targets](../../../../openspec/changes/archive/2026-10-21-handle-withdrawn-unavailable-targets/proposal.md)
implementa questo trattamento ed è adottata in development (CLN-034).

Lo stato misura e il riferimento esplicito dei target tracciati non erano
alimentati dall'interpretazione (CLN-033). La change
[maintain-target-measure-state](../../../../openspec/changes/archive/2026-10-21-maintain-target-measure-state/proposal.md)
li ricava a ogni controllo dalle interpretazioni validate, con un limite
configurabile per le misure dalla fine ignota; è adottata in development
(CLN-035).

La matrice CLN-027 circoscrive il lavoro successivo: interpretazioni recenti
pendenti, confronto continuativo del canale aggiuntivo, atti richiamati e
accettazione per fonte. La motivazione di esclusione della piattaforma per
termini di riuso nella configurazione live è storica e superata dal piano
CLN-012; la raccolta ordinaria della piattaforma non è però registrata
nell'ambiente ispezionato. Revisionare questo limite con evidenze e preview,
senza cambiare retroattivamente configurazioni, campagne o accettazione.

CLN-017 supera la lacuna di integrazione del worker descritta da CLN-007:
l’estrazione primaria completa ora alimenta le misure del dominio con legami alle
evidenze, validità letterale e confine di conoscenza. Gli aggiornamenti collegati
sono applicati solo con entrambe le misure sostenute; un’attivazione del COC non
inventa una fase operativa. Valutazioni, canali piattaforma, risorse mancanti e
fonti sospese sono esclusi da questo ingresso. La situazione segnala anche i
primi avvisi non interpretati, senza richiedere una misura precedente, e distingue
l’elaborazione dall’accettazione pendente. Il recupero delimitato dei risultati
conservati non certifica l’intero corpus né corregge i falsi positivi del modello.

La criticità CFR corrente per la zona A4 è ora determinata dalle mappe PDF
conservate, con sette rischi per oggi/domani e pagine di evidenza; vedere
[TOS-014](../README.md#tos-014--criticità-della-zona-a4-determinata-dai-poligoni-pdf).
Questa verifica regionale non risolve automaticamente la validità delle singole
misure comunali: un atto diverso per data/oggetto non chiarisce per inferenza il
conflitto agosto/settembre di un’altra comunicazione.

CLN-020 supera il fallimento di merge della riapertura parziale di CLN-016 nel
replay delle risposte conservate e nelle fixture sintetiche con PostgreSQL:
grafia originale dei luoghi, riapertura, restrizioni e COC mantengono evidenze
separate. Catalogo v25 adottato in development; rivalutazione dello stesso contratto
verificata con 14/14 confronti. CLN-021 distingue il recupero selettivo delle
versioni archiviate dalla prova ordinaria ancora da completare.
La correttezza semantica dell'intero corpus resta da completare. Date in conflitto, termini condizionali senza
inizio stabilito e ambiti territoriali mancanti rimangono indeterminati; una
misura visibile non viene dichiarata automaticamente vigente oggi.

Trial e accettazione restano quelli del coverage tracker. Le lacune dei canali secondari vanno registrate separatamente dalle omissioni nel perimetro primario. Consultare il registro privato per errori e recuperi dell'ambiente; non considerarli una certificazione pubblica.

Prima dell'accettazione controllare l'ultima regressione della fonte: un esito
fallito richiede una rivalutazione corretta dello stesso contratto, con gli esiti
attesi revisionati e i casi non eseguiti completati. Un recupero dell'acquisizione
o un test sintetico positivo non chiude da solo quel report. Vedere CLN-005.

## Registro delle scoperte

### CLN-055 — Confronto automatico dei rilanci con le emissioni CFR

Il 2026-12-20 in development, sul sito comunale rev. 2 e su
`cfr-criticality` rev. 3, le prove sugli originali conservati hanno
chiarito CLN-049 e CLN-054. Per l’11 novembre il sommario comunale
accorpa i rischi, mentre la descrizione distingue due fasce. Le due
righe della descrizione concordano con il CFR. Il 12 novembre la
differenza di rischio rimane visibile a parità di orari. Per il 19
novembre il confronto separa reticolo minore e vento.

Correzione applicata e verificata con prove sintetiche, PostgreSQL isolato
e ricevute automatiche. Il controllo registra il passaggio originale di
ciascuna fascia e segnala eventuali divergenze del sommario. Più emissioni
compatibili richiedono ancora verifica. L’applicabilità temporale della
mappatura di zona resta irrisolta. Non dedurre conferma di edizione,
assenza di allerta o accettazione della fonte.

Vedere [TOS-027](../README.md#tos-027--confronto-automatico-con-le-tabelle-storiche),
[task 42](../../../../openspec/changes/define-toscana-alert-service/tasks.md)
e registro privato `regional-notices-20261220`.

### CLN-054 — Allerta del 19 novembre e classificazione dei rilanci comunali

Il 2026-12-20 in development, sul sito del Comune rev. 2, la verifica del
testo conservato per la classificazione ha confermato il falso negativo
di CLN-049. Il segmento conteneva il messaggio di allerta e i due rischi.
La citazione a sostegno dell’esclusione riguardava il piè di pagina.

Correzione applicata e verificata sulla sola versione interessata. Dopo
la validazione della risposta del modello, il classificatore riconosce
alcune formule esplicite di emissione o proroga con colore, rischio e
orari nello stesso passaggio. La versione rielaborata risulta pertinente
con motivo `regional_warning`. L’estrazione è completata senza misure
locali. La lettura storica precedente alla correzione conserva l’esclusione.

La [verifica del campione](../../../operations/calcinaia-coverage.md#seguito-della-verifica-di-novembre--20-dicembre-2026)
e [TOS-026](../README.md#tos-026--rischi-e-orari-nei-rilanci-di-calcinaia)
distinguono le misure locali dalle allerte regionali. Rimane aperta la
differenza di denominazione del rischio per il 12 novembre. Vedere il
[task 41](../../../../openspec/changes/define-toscana-alert-service/tasks.md)
e il registro privato `classification-20261220`.

### CLN-053 — Confronto delle misure locali

Il 2026-12-20 in development, sul sito comunale rev. 2 e su Cittadino
Informato rev. 1, il riesame degli abbinamenti di CLN-052 ha mostrato
citazioni duplicate tra campi, apostrofi tipografici nei PDF e luoghi
inclusi nell’oggetto della misura. Una pagina può citare anche un atto
revocato con una grafia diversa del numero.

Correzione applicata e verificata con esempi sintetici, PostgreSQL isolato
e ricevute del worker di sviluppo. Le selezioni OCR risalgono ai passaggi
conservati. Il confronto distingue l’assenza di estrazione dalla mancanza
di un riferimento certo all’atto. Una data di pubblicazione o una durata
approssimativa non stabiliscono edizione o scadenza. Vedere il
[task 40](../../../../openspec/changes/define-toscana-alert-service/tasks.md)
e il registro privato `semantic-20261220`.

Restano da verificare gli estremi mancanti sui documenti originali e sugli
eventuali atti espressamente citati. La concordanza su azione e oggetto
lascia aperta la conferma della misura quando manca l’identità dell’atto.
Lo stato delle fonti resta nel [registro di copertura](../../../coverage.md).

### CLN-052 — Abbinamento degli avvisi agli articoli comunali

Il 2026-12-20 in development, sul sito comunale rev. 2 e su Cittadino
Informato rev. 1, il riesame di CLN-051 ha confermato che gli elenchi
ripetono i titoli degli articoli e che due notizie possono condividere
un PDF. Trattini, virgolette e apostrofi tipografici possono differire.

Correzione applicata e verificata con prove sintetiche, PostgreSQL isolato,
confronto sugli originali conservati e ricevute automatiche. Il verificatore
usa il percorso di dettaglio configurato e cerca un unico documento che
soddisfi tutti i riscontri trovati. I testi di prova restano letterali.
Vedere [task 39](../../../../openspec/changes/define-toscana-alert-service/tasks.md),
[procedura](../../../operations/cittadino-informato.md#raccolta-e-confronti-continuativi--task-313)
e registro privato `matching-20261220`.

L’aggiornamento meteo del 25–26 novembre resta senza riscontro univoco.
La notizia simile esaminata riporta le stesse due scadenze, ma il titolo
e il testo differiscono. Verificare che si tratti della stessa edizione. Per i
documenti individuati resta separata la verifica di atto, edizione e validità.

### CLN-051 — Sito comunale come fonte primaria dei confronti automatici

Il 2026-12-20 in development il [verificatore](../../../../internal/backend/domain/verification_worker.go)
ha escluso l’albo di supporto sia dalla ricerca dei documenti sia dalla
selezione della fonte. Il sito comunale (rev. 2) resta la primaria per
Cittadino Informato (rev. 1), con l’albo (rev. 1) riservato agli atti citati.
La correzione di CLN-050 è applicata e verificata con prove sintetiche,
PostgreSQL isolato e nuove ricevute del worker ordinario. Le ricevute
precedenti restano consultabili. Vedere il [task 38](../../../../openspec/changes/define-toscana-alert-service/tasks.md)
e il registro privato `primary-20261220`.

Resta da verificare l’identità dei documenti quando più pagine comunali
corrispondono allo stesso avviso. Conservare l’incertezza finché mancano
una corrispondenza univoca o prove sufficienti su atto, edizione e validità.

### CLN-050 — Fonte primaria nel confronto con Cittadino Informato

Verifica del 2026-12-20 in development, registro privato `audit-flow-20261220`.
Osservazione confermata sui dati conservati, senza modifiche operative.

Per gli avvisi del 18 e del 19–20 dicembre, il dettaglio API identifica
la versione acquisita e classificata come rilancio regionale. Una misura
locale richiede evidenza propria. Nel confronto automatico delle misure
il verificatore considera anche l’albo di supporto come fonte comunale
concorrente. Una prova sintetica riproduce l’ambiguità in entrambi gli
ordini delle due fonti. La raccolta diretta rimane indipendente.

[Selezione della fonte](../../../../internal/backend/domain/verification_worker.go)
e [specifica](../../../../openspec/changes/define-toscana-alert-service/specs/official-source-ingestion/spec.md).
Si propone di escludere l’albo dalla scelta della fonte primaria, mantenendolo
per gli atti citati. Riprovare anche con due vere fonti primarie e verificare
che in quel caso il confronto resti sospeso.

### CLN-049 — Un’allerta recente erroneamente esclusa e lacune storiche

- **Data e ambito:** 2026-11-28, development, fonte comunale revisione 2 e Cittadino Informato revisione 1. Confronto in sola lettura di tre sezioni comunali, elenco generale nella finestra 29 ottobre–28 novembre, originali registrati, risultati ordinari e dettaglio API.
- **Confermato:** l'[allerta del 19 novembre](https://www.comune.calcinaia.pi.it/novita/allerta-meteo-giovedi-19-novembre) riporta giallo per reticolo minore e vento con orari distinti, presenti anche nelle proiezioni conservate del CFR per A4. Il risultato comunale è `classified_not_relevant` senza estrazione. Nove altre allerte recenti hanno un risultato di estrazione riuscito senza fatti strutturati di rischio e validità attribuiti all’avviso comunale. Dieci avvisi meteo o misure collegati più vecchi risultano `not_processed` nella vista API.
- **Intervento:** da valutare la correzione del falso negativo del 19 e il riesame degli avvisi storici senza esito disponibile. Il confronto con le proiezioni CFR evidenzia inoltre discrepanze per l’11 e il 12 novembre da verificare sulle singole edizioni originali. Evidenze operative private nel registro `audit-20261128`.

### CLN-048 — PDF verificati dopo la preview e merge degli ambiti incerti

- **Data e ambito:** 2026-10-24, seguito richiesto dall'operatore su Calcinaia, revisione 2, development. Lettura delle risorse già conservate, correzioni software e due selezioni ordinarie della sola versione completa rimasta fallita; nessuna rielaborazione dell'intero storico.
- **PDF e selezione:** i sei casi prioritari di CLN-047 hanno una verifica completa sotto revisione 2 successiva alla preview. Riletti con hash e dimensioni corrispondenti 12 originali/PDF. La selezione ammette la sola preview HTML priva di metadati/elaborazioni proprie quando un'acquisizione successiva, entro il confine di conoscenza, verifica l'identico originale e soltanto PDF obbligatori conservati della stessa fonte. Una risorsa osservata dalla preview non può cambiare o sparire. La verifica più recente prevale sulla prima creazione di una versione già conservata.
- **Primo esito:** il replay in sola lettura recupera cinque risultati prioritari e un ulteriore storico; l'avviso del 20 agosto mostra il proprio fallimento ordinario. Da 61 supportati e 228 non elaborati si passa a 67 supportati, 221 non elaborati e un fallito, senza trasformare il fallimento in successo.
- **Errore di estrazione:** il vecchio output riferiva una citazione di 4093 byte scartata dalla validazione. La prima rielaborazione delimitata con il corpo articolo della revisione 2 supera questa causa, ma termina in `extraction_merge_conflict`: il merge rifiuta misure dello stesso tipo/soggetto con luogo ignoto e luogo specifico, pur sostenute separatamente.
- **Correzione e secondo esito:** il catalogo separato di estrazione v30 conserva entrambi gli ambiti e le loro evidenze/candidati temporali, lasciando il luogo ignoto non determinato. Prompt e modello restano quelli precedenti. La seconda selezione della stessa versione completa riesce; rilettura e nuova validazione confermano dieci righe estratte/proiettate. Sono evidenze con precisione diversa, non una certificazione di dieci provvedimenti distinti: soggetti ampi e ambiti sovrapposti restano limiti semantici da riesaminare.
- **Interfacce e storico:** i listener development effettivi restituiscono 68 avvisi `supported` e 221 `not_processed` su 289; le 14 pagine di elenco restano separate. Tutti i 21 casi prioritari risultano supportati con le rispettive incertezze. API/MCP coincidono per ricerca paginata, dettagli, copertura e misure. Le 21 misure note prima della rielaborazione sono identiche al loro confine storico; le dieci nuove proiezioni compaiono solo alla conoscenza successiva.
- **Verifica software:** test Go completi e vet; integrazione PostgreSQL e race su estrazione/query; verifiche negative per PDF cambiati, mancanti, opzionali, non PDF, verifiche troppo vecchie/future e selezione dell'ultima verifica. Il replay offline di sette finestre conservate su cinque casi restituisce le stesse misure del precedente v29; classificazione, linking, OCR e discovery storici sono evidenze riusate, non rieseguite per questo confronto. Non è una nuova prova completa del contratto con risposte fresche del modello.
- **Adozione e contabilità:** public/admin e il singolo worker adottano v30; cinque altri container e tutti i controlli delle fonti restano invariati. Preservati gli hash dei 69 cataloghi precedenti e i due fallimenti di estrazione. Le due selezioni generano 22 chiamate locali attribuite: quattro classificazioni, otto finestre di estrazione e dieci linking; nessun nuovo OCR del PDF. I tre linking ambigui e una risposta di linking invalida restano `unresolved`, senza collegamenti inventati.
- **Limiti e prossima verifica:** precisione degli ambiti e delle relazioni, validità non determinabile di CLN-045 e accettazione 31.5 restano aperte; i 221 avvisi storici non sono stati classificati d'ufficio. Nessuna accettazione, attivazione pubblica ordinaria o azione in produzione. Evidenze private `preview-pdf-recovery-20261024`; task 37.1–37.4 del [servizio Toscana](../../../../openspec/changes/define-toscana-alert-service/tasks.md).

### CLN-047 — Preview coerente e versioni ordinarie nuovamente visibili

- **Data e ambito:** 2026-10-24; fonte `calcinaia-municipal`, revisione 2, development. Diagnosi su PostgreSQL/API, test sintetici, replay in sola lettura e successiva adozione su public/admin; nessuna nuova consultazione dei siti delle fonti o chiamata al modello.
- **Causa confermata:** tutti i 243 avvisi `not_processed` di CLN-046 sono versioni della preview del 23 ottobre prive di trigger, run e manifest. Il ramo senza policy esplicita degli allegati conservava solo l'HTML con metadati vuoti. I controlli ordinari riusavano versioni complete precedenti con data d'elenco, mentre l'API selezionava la preview in base alla prima acquisizione. Fra questi avvisi, 17 sono recenti e quattro più vecchi hanno misure irrisolte; 68 hanno una classificazione su versioni precedenti.
- **Correzione:** preview e raccolta ordinaria usano lo stesso percorso di conservazione per data, PDF necessari, permessi e riferimenti mancanti. La preview non aggiorna il tracker né pianifica interpretazioni. La selezione pubblica risolve la sola copia legacy completa, senza metadati o elaborazioni proprie, verso la versione ordinaria con stesso emittente e risorse identiche e sola data d'elenco aggiunta, verificata da un'acquisizione finalizzata sotto la revisione attiva entro il confine di conoscenza. Le vere revisioni, le preview elaborate, i dettagli di versione espliciti e tutte le versioni storiche restano disponibili.
- **Verifica sui dati conservati:** da 46 a 61 avvisi `supported` su 289; da 243 a 228 `not_processed`. Recuperati 12 dei 17 recenti e tre dei quattro più vecchi prioritari. Le 14 pagine di elenco rimangono separate dai conteggi degli avvisi. Dei 228 residui, 222 sono storici fuori dalla finestra recente senza misure irrisolte; gli altri sei omettono nella preview un PDF conservato dalla versione ordinaria e non superano il confronto delle risorse. Nessun risultato è stato copiato o prodotto dal modello.
- **Storico e interfacce:** replay al 23 ottobre prima della preview e prima della successiva verifica ordinaria invariato; 20 misure storiche e 21 correnti invariate. API/MCP coincidono per ricerca paginata, misure, copertura e dettagli dei 21 avvisi prioritari, prima su trasporto isolato e poi sui listener development effettivi. Il replay usa connessioni PostgreSQL in sola lettura e viste in memoria; la verifica sui listener ordinari usa le loro viste salvate.
- **Adozione:** sostituiti soltanto public/admin; worker e altre cinque dipendenze conservano le identità precedenti. Controlli di tutte le fonti invariati; readiness, separazione delle interfacce e verifiche dei segreti superate. Test Go completi, integrazione PostgreSQL acquisizione/query, race mirati, vet e specifiche rigorose superati.
- **Limiti e prossima verifica:** i sei casi con PDF richiedono un confronto completo e delimitato delle risorse; non sono stati rielaborati o dichiarati supportati. Il residuo OCR storico, i rifiuti del modello, l'osservazione della revisione 2 e il task 31.5 restano separati. Produzione, accettazione e validità non determinabile di CLN-045 invariate.
- **Evidenza:** registro privato `preview-consistency-20261024`, con replay, confronto effettivo API/MCP, identità dei container e configurazione di rollback. Task 36.1–36.4 del [servizio Toscana](../../../../openspec/changes/define-toscana-alert-service/tasks.md).

### CLN-046 — Progresso ordinario sulla revisione 2 e residuo da elaborare

- **Data e ambito:** 2026-10-24, circa 13:20–13:23 UTC; development, PostgreSQL in sola lettura e API locale. Nessuna nuova consultazione dei siti delle fonti, esecuzione forzata o modifica dei controlli.
- **Raccolta:** revisione 2 municipale attiva; ultimo controllo completo alle 12:48 UTC, cadenza 3600 secondi. Piattaforma completa alle 13:14 UTC, cadenza 600 secondi. Entrambe senza errori consecutivi.
- **Progresso dopo la regressione superata del 23 ottobre:** 46 classificazioni, 32 tentativi OCR e due estrazioni municipali riusciti; due classificazioni e due estrazioni della piattaforma riuscite. Un tentativo di linking rifiutato termina nel job riuscito con risultato `unresolved` / `output_invalid`: non è un collegamento verificato.
- **Vista API paginata:** 289 avvisi municipali, 46 `supported` e 243 `not_processed`; le ulteriori 14 pagine di elenco sono conteggiate separatamente. Piattaforma: 64 documenti, 60 `supported`, uno `partial`, due `failed`, uno `not_processed`. Ogni fonte è letta su una propria vista salvata. Questi conteggi non hanno la finestra temporale dell'audit del 4 ottobre e non ne misurano direttamente la variazione.
- **Residuo operativo:** 80 job OCR `queued` e uno `retry_wait`, non archiviati, tutti creati nel settembre 2026 e rinviati con `provider_scope_held`. Non sono nuovi fallimenti dell'estrazione sulla revisione 2. La preview non interpretata di CLN-044 e i documenti visibili non elaborati restano distinti dal conteggio dei job.
- **Confronti:** 112 ricevute della piattaforma nelle ultime 24 ore; la presenza delle ricevute non dimostra corroborazione.
- **Conseguenza e prossima verifica:** raccolta e nuove elaborazioni proseguono, ma osservazione della revisione 2, smaltimento del residuo e qualità dell'intero perimetro restano da verificare prima del task 31.5. Accettazione pending e controlli di pubblicazione conservati; nessuna nuova determinazione della validità delle misure di CLN-045.
- **Evidenza:** registro privato `calcinaia-progress-20261024`, riepiloghi PostgreSQL e API; nessun nuovo confronto MCP.

### CLN-045 — Ordinanze di agosto e settembre senza revoca documentata

- **Data e ambito:** 2026-10-23. L'operatore ha chiesto di togliere dal riepilogo le misure di agosto e settembre ormai superate.
- **Verifica:**
  - Dal 15 agosto al 23 ottobre l'albo pretorio contiene 165 atti. Nessuno revoca le ordinanze 34/2026 e 38/2026, valide «fino al termine dell'emergenza», né quelle di attivazione del COC.
  - Nei 423 avvisi comunali e di Cittadino Informato successivi al 10 settembre non ci sono riaperture né dichiarazioni di fine emergenza.
  - Gli unici indizi indiretti riguardano i cimiteri: la consultazione degli elenchi sul posto del 16 settembre e «Cimiteri sempre aperti» del 20 ottobre. Per quest'ultimo il sito comunale e Cittadino Informato indicano date diverse.
- **Decisione:** l'operatore ha scelto di lasciare le misure con «validità non determinabile». L'età di una misura non ne stabilisce la cessazione, e non è stata introdotta né una cessazione dichiarata né un collegamento automatico alla fine dell'allerta regionale.
- **Evidenza:** registro privato `calcinaia-revocations-20261023`.

### CLN-044 — Estrazione stabilizzata con il corpo dell'articolo

- **Data e ambito:** 2026-10-23; seguito di CLN-043.
- **Causa osservata:** le finestre di estrazione contenevano l'intera pagina, cioè 4,4–4,6 KB di cui circa 2 KB di intestazione, navigazione e footer del sito. Il modello locale a volte copiava l'intera finestra come citazione, due volte. Le citazioni oltre i 1000 byte vengono scartate, oppure la risposta raggiunge il limite di 4096 token. Lo stesso errore compare nelle esecuzioni ordinarie del 21 e 22 ottobre.
- **Correzione:** la revisione 2 della configurazione dichiara il contenitore `#block-comuni-theme-content` come corpo dell'articolo (`local_processing`).
  - Verificato su tutte le 8241 versioni conservate (368 documenti): una sola corrispondenza non vuota ogni volta.
  - Il testo escluso è solo la cornice fissa del sito. Titolo, date, testo e ultimo aggiornamento restano inclusi.
  - L'input HTML si riduce del 35%.
  - La stessa revisione aggiorna i limiti di provenienza: Cittadino Informato e albo sono fonti separate, non esclusioni.
- **Difetto collaterale:** con `local_processing` attivo, la chiave del run di estrazione superava i 200 byte e ogni avvio falliva. La chiave ora è limitata come per la classificazione; le identità esistenti non cambiano.
- **Esito:**
  - Stesso contratto di quattordici controlli: tutte le chiamate concluse regolarmente, nessuna omissione. Il conflitto di date mantiene la riserva già nota.
  - La rielaborazione delimitata delle versioni 28211 e 28213 sulla revisione 2 dà le stesse misure:
    - l'aggiornamento conserva la chiusura del sottopasso di via Maremmana;
    - il monitoraggio non ha più il divieto aggregato.
  - API e MCP coincidono; la vista al momento dell'adozione è invariata.
  - La regressione superata è registrata sulla revisione 2.
- **Limiti:**
  - Le 297 versioni create dalla preview della revisione 2 non sono interpretate.
  - Le altre versioni restano con l'input precedente fino a nuova acquisizione o rielaborazione.
  - L'accettazione richiede ancora un periodo di osservazione sulla revisione 2.
  - Il modello locale resta non deterministico: la stabilità è osservata su questi casi, non dimostrata.
- **Evidenza:** registro privato `extraction-stabilization-20261023`.

### CLN-043 — Rivalutazione del dossier: regressione v29 non superata

- **Data e ambito:** 2026-10-23; task 31.5. Lo stesso contratto di quattordici controlli è stato rieseguito sulla configurazione corrente: estrazione v29, modello locale `qwen3.5-9b`, temperatura 0, seed 42, senza thinking, tre tentativi.
- **Esito:**
  - Classificazione 7 su 7, compresi museo e scacchi non pertinenti.
  - Linking 2 su 2.
  - Conflitto agosto/settembre conservato sui cimiteri.
  - Due omissioni in estrazione: l'aggiornamento con le strade liberate ha dato tre risposte non valide, e il sottopasso di via Maremmana manca anche nell'ultima versione ordinaria; la riapertura parziale ha dato tre risposte troncate per lunghezza.
  - L'elaborazione ordinaria dello stesso giorno estrae invece la riapertura parziale: il modello locale non è riproducibile su questi casi.
- **Decisione:** l'esito fallito è registrato nel registro di development, collegato alla v27 del 4 ottobre. L'accettazione resta pending, i recuperi d'archivio della fonte sono bloccati fino a una suite superata e nessuna configurazione è stata modificata.
- **Limiti:** i limiti di provenienza della configurazione attiva sono superati, perché indicano ancora Cittadino Informato e l'albo come esclusi. Correggerli richiede una nuova revisione della configurazione e quindi una nuova accettazione. Accettazione invariata nel coverage tracker.
- **Evidenza:** registro privato `acceptance-31-5-20261023`.

### CLN-042 — Atti citati recuperati e validità chiarita

- **Data e ambito:** 2026-10-23; development, dopo l'adozione della change [`acquire-referenced-albo-acts`](../../../operations/referenced-acts.md) e la registrazione della fonte `calcinaia-albo`. La fonte non è mai pianificata né pubblica e serve solo gli atti citati da `calcinaia-municipal`.
- **Comportamento verificato:** rielaborazione delimitata delle tre versioni di CLN-041, scelta dall'operatore.
  - **Avviso del 9 settembre:** il riferimento «apposita ordinanza» si risolve nell'unica ordinanza compatibile, la 38/2026 (registro 660). Il decreto 9/2026 con lo stesso oggetto è escluso. L'atto è conservato una sola volta, con pagina di dettaglio e PDF non firmato, e passa solo dall'OCR. Le cinque misure diventano condizionali dalle 00:00 del 10 settembre, «fino al perdurare dell'emergenza», con l'atto come evidenza tramite link ufficiale.
  - **Avviso del 20 agosto:** l'ordinanza 34/2026 allegata chiarisce tre misure dalle 18:00 del 20 agosto. L'attivazione delle funzioni di supporto sta nel DISPONE, non nell'ORDINA, e resta indeterminata.
  - **Monitoraggio del 21 agosto:** esito `ambiguous`, perché tre ordinanze (33, 34 e 35/2026) sono compatibili per categoria, data e oggetto. La validità resta indeterminata.
- **Verifiche:** API e MCP coincidono per ricerca e situazione. Al confine precedente l'adozione misure e validità sono identiche. La rielaborazione del monitoraggio ha sostituito le 8 misure della versione precedente equivalente con 9 nuove (CLN-040).
- **Limiti:** gli avvisi già proiettati prima dell'adozione si risolvono solo a una nuova proiezione. Il locator dell'atto allegato non riporta il numero. Il parser riconosce il modello delle ordinanze contingibili e urgenti di protezione civile; gli altri modelli restano `clarification_unavailable`. Accettazione invariata nel coverage tracker.
- **Evidenza:** registro privato `referenced-acts-20261023` (sottocartella `adoption`).

### CLN-041 — Atti citati dagli avvisi pertinenti (task 31.4)

- **Data e ambito:** 2026-10-23; inventario in sola lettura dell'ultima versione dei 427 documenti di `calcinaia-municipal` e della piattaforma, consultazione dell'albo pretorio comunale (JCityGov, «Storico atti»).
- **Osservazione confermata:**
  - Su 23 avvisi pertinenti, gli atti citati per misure meteo sono due ordinanze sindacali di protezione civile.
  - **Ordinanza 34/2026** (20 agosto): allegata all'avviso arancione del 20 agosto e già conservata. Il monitoraggio del 21 agosto la richiama come «ordinanza comunale», senza estremi.
  - **Ordinanza 38/2026** (9 settembre, registro 660): non allegata né collegata. L'avviso del 9 settembre la cita come «apposita ordinanza».
  - L'ordinanza 1050/2026 di via del Marrucco è conservata come allegato, ma non riguarda il meteo.
  - Il link all'albo nel footer delle pagine è navigazione, non un riferimento.
- **Chiarimento autorevole:** l'ordinanza 38/2026 dispone chiusure, divieti e sospensione delle scuole «a partire dalle ore 00.00 del giorno 10 settembre 2026, fino al perdurare dell'emergenza». Il conflitto agosto/settembre dell'avviso (CLN-016) è quindi chiarito dall'atto, che fa fede rispetto al testo dell'avviso. Nel sistema le cinque misure restano con validità indeterminata, perché oggi il servizio non acquisisce atti dall'albo.
- **Avviso del 20 agosto rielaborato:** la classificazione era fallita il 18 settembre (`provider_rejected`) e l'interpretazione era stata archiviata il 23 settembre. Con un recupero d'archivio autorizzato e limitato alla sola versione, l'avviso risulta pertinente e pubblica 4 misure, 3 con evidenza nell'ordinanza allegata. La validità resta indeterminata anche qui, perché la fine «fino al perdurare dell'emergenza» non è un termine. API e MCP coincidono; prima del recupero la selezione è identica (24 misure).
- **Prossima verifica:** la change [`acquire-referenced-albo-acts`](../../../../openspec/changes/archive/2026-10-23-acquire-referenced-albo-acts/proposal.md) pianifica l'acquisizione delimitata degli atti citati e il chiarimento delle date delle misure. Il task 31.4 resta aperto. Accettazione invariata nel coverage tracker.
- **Evidenza:** registro privato `referenced-acts-20261023`.

### CLN-040 — Misure correnti dall'ultima proiezione equivalente

- **Data e ambito:** 2026-10-23; misure pubbliche di Calcinaia in development dopo l'adozione nel servizio `public` della change [`replace-equivalent-version-measures`](../../../operations/equivalent-interpretations.md#current-measures).
- **Comportamento verificato:** la ricerca delle misure e la situazione comunale escludono le misure di una versione quando una versione successiva dello stesso documento, con input di interpretazione equivalente, ha un'estrazione valida con misure proiettate. Rispetto a CLN-039, le misure correnti passano da 29 a 24:
  - l'avviso di criticità del 9 settembre mostra solo le 5 misure della versione rielaborata;
  - l'aggiornamento sull'avviso di criticità mostra solo le 2 misure dell'elaborazione del 21 ottobre.

  Le revisioni reali (allerta del 9–10 ottobre, ponte sull'Arno, via del Marrucco) mantengono tutte le misure. Due versioni equivalenti dell'allerta del 9–10 ottobre non erano già nella selezione pubblica e restano escluse.
- **Verifiche:** API e MCP coincidono per ricerca e situazione. Prima delle proiezioni del 21–22 ottobre la selezione è identica a quella precedente all'adozione (23 misure). Nessuna misura, estrazione o ricevuta è modificata: la sostituzione riguarda solo la presentazione.
- **Limiti:** lo stato dei documenti seguiti (CLN-035) continua a contare le misure di tutte le versioni, in modo conservativo. Le revisioni reali del testo restano affidate al linking. Accettazione invariata nel coverage tracker.
- **Evidenza:** registro privato `equivalent-measures-20261023`.

### CLN-039 — Misure duplicate tra versioni dello stesso avviso

- **Data e ambito:** 2026-10-22; misure pubbliche di Calcinaia in development, lettura in sola consultazione.
- **Osservazione confermata:** 5 documenti su 7 con misure pubbliche hanno misure provenienti da più versioni. Le misure di una versione più nuova si sommano a quelle precedenti, perché la sostituzione esiste solo tra estrazioni della stessa versione e il linking tra versioni le collega solo in parte. Due casi hanno input di interpretazione equivalente, quindi testo identico interpretato più volte:
  - avviso di criticità del 9 settembre: 3 misure della prima versione e 5 della rielaborazione del 31.2, di cui una sola collegata;
  - aggiornamento sull'avviso di criticità: elaborazione ordinaria del 21 ottobre.

  Gli altri tre (allerta del 9–10 ottobre, ponte sull'Arno, via del Marrucco) sono revisioni reali del testo.
- **Interpretazione:** per gli input equivalenti, la sostituzione già applicata alla stessa versione può estendersi senza dedurre cessazioni dalla scomparsa, perché il testo è identico. Per le revisioni reali, l'accumulo è conforme alla regola che la scomparsa non stabilisce la cessazione; il consolidamento resta affidato al linking.
- **Prossima verifica:** proposta di una change per le versioni equivalenti; valutazione separata del linking tra revisioni. Accettazione invariata nel coverage tracker.
- **Evidenza:** consultazione dell'API e del database del 22 ottobre; nessun dato modificato.

### CLN-038 — Rielaborazione delimitata del task 31.2

- **Data e ambito:** 2026-10-22; sette versioni rielaborate una per una in development con la configurazione di estrazione `v29`, attore `operator-reprocessing-31-2-20261022`. La versione 29179 è esclusa di proposito: unico caso positivo reale della `v29`, ma non meteo e frutto di una classificazione errata.
- **Esiti:**
  - L'interruzione Enel del 4 settembre è ora classificata non pertinente.
  - L'avviso di criticità del 9 settembre ha misure estratte con un risultato proprio, senza più carry-forward.
  - L'allerta del 7–8 ottobre e il monitoraggio del 21 agosto restano rifiutati, con l'interpretazione equivalente portata avanti.
  - I tre controlli negativi non meteo (strada provinciale 5 e via del Marrucco ancora rifiutati, il ponte sull'Arno estratto dopo la correzione qui sotto) danno l'esito atteso.
  - Il modello locale non è risultato deterministico su questi casi: alcuni esiti cambiano rispetto all'elaborazione precedente.
- **Difetto corretto:** una misura con luogo, inizio e fine tutti determinati veniva serializzata con campi indeterminati `null`, rifiutati dal database. L'intera estrazione del documento andava persa. La correzione salva un elenco vuoto; dopo l'adozione nel worker, il ponte sull'Arno risulta estratto.
- **Verifiche:** API e MCP coincidono per tutte le versioni, ora e al confine precedente alla rielaborazione. A quel confine interpretazioni e misure sono identiche all'istantanea iniziale. Cambia solo lo stato di aggiornamento, che riflette il momento della consegna.
- **Limiti:** le versioni rielaborate non certificano il modello sul resto del corpus. Accettazione invariata nel coverage tracker.
- **Evidenza:** registro privato `reprocessing-31-2-20261022`.

### CLN-037 — Interpretazioni equivalenti portate avanti in development

- **Data e ambito:** 2026-10-22; `calcinaia-municipal` e piattaforma in development, dopo l'adozione della change [`carry-forward-equivalent-interpretations`](../../../operations/equivalent-interpretations.md) e della configurazione di estrazione `v29` (CLN-036).
- **Comportamento verificato:** le ultime versioni dell'avviso di criticità del 9 settembre, del monitoraggio del 21 agosto e dell'allerta del 7–8 ottobre, nate solo da cambi di template, risultano `supported` con l'interpretazione della versione precedente equivalente. I limiti indicano versione, run e configurazione d'origine e l'esito proprio della nuova versione (`extraction_merge_conflict`, `extraction_output_schema_invalid`, `extraction_evidence_invalid`). API e MCP coincidono sulla stessa vista salvata. Un secondo prima di ogni nuova versione, la storia mostra la versione precedente con il suo risultato.
- **Copertura:** nella finestra di CLN-027 risultano supportati 53 avvisi su 54 (resta la citazione parafrasata del 4 settembre). Negli ultimi 30 giorni 66 su 67 (resta l'avviso non meteo sui lavori del ponte). Nessun candidato equivalente sulla piattaforma.
- **Limiti:** l'interpretazione portata avanti viene dalla configurazione precedente e non certifica il nuovo modello. Il risultato proprio di una versione la sostituisce non appena viene registrato. Impronte scritte dal nuovo worker per nuovi run da osservare al prossimo ciclo ordinario. Accettazione invariata nel coverage tracker.
- **Evidenza:** registro privato `carry-forward-20261022`.

### CLN-036 — Interpretazioni pendenti diagnosticate dalle risposte conservate

- **Data e ambito:** 2026-10-22; `calcinaia-municipal` e `calcinaia-cittadino-informato` in development, PostgreSQL in sola lettura, ricerca documentale API su un'unica vista salvata, task 31.2.
- **Osservazione confermata:** dei 14 avvisi pendenti di CLN-027, tredici hanno ora una classificazione valida sull'ultima versione. Il quattordicesimo (interruzione di energia elettrica del 4 settembre, non meteo) conserva una citazione che parafrasa il testo: il rifiuto è corretto e non viene riparato. Nella finestra di CLN-027 risultano supportati 52 avvisi su 54; negli ultimi 30 giorni 65 su 67.
- **Cause attuali:** i fallimenti recenti sono di estrazione con il modello locale primario del development: riferimenti all'evidenza sbagliati o fuori tabella, `kind` non sostenuto dal predicato, citazione copiata senza lo spazio prima del punto, risposta troncata per aver copiato l'intera pagina, conflitto di unione non riproducibile senza nuova chiamata. Alcune notizie non meteo (lavori su ponte e strada provinciale, immobile pericolante) sono state classificate pertinenti. Questi rifiuti sono corretti.
- **Difetti del software corretti:** `vieta`/`vietato` non erano riconosciuti come predicato di un divieto, ora accettati nelle forme positive con configurazione di estrazione `v29`, mentre il percorso legacy resta invariato. L'etichetta diagnostica `normalization` segnalava citazioni che il parser accetta, nascondendo la causa reale. Verifiche: casi sintetici positivi e negativi e riesecuzione delle sei risposte conservate.
- **Regressione dello stato documento:** l'avviso di criticità del 9 settembre, il monitoraggio del 21 agosto e l'allerta del 7–8 ottobre avevano estrazioni valide su versioni precedenti. Le versioni del 15 e 21 ottobre hanno testo di interpretazione identico, ma sono state rielaborate con la nuova configurazione locale e sono fallite. Le misure della versione precedente restano pubblicate con la loro evidenza, mentre l'API del documento mostra l'ultima versione come `failed` senza rimandare all'interpretazione valida. Il comportamento segue i confini di configurazione attuali; la change `carry-forward-equivalent-interpretations` lo corregge.
- **Prossima verifica:** la `v29` è adottata in development insieme al carry-forward (CLN-037). Rielaborazione delimitata e confronto API/MCP sono completati in CLN-038. Accettazione invariata nel coverage tracker.
- **Evidenza:** registro privato `quotation-diagnosis-20261022`.

### CLN-035 — Notizie con misure aperte di nuovo ricontrollate

- **Data e ambito:** 2026-10-21; `calcinaia-municipal` e le altre fonti comunali del development dopo l'adozione della change `maintain-target-measure-state`.
- **Comportamento verificato:** il primo controllo dopo l'adozione ricava gli stati di tutti i target. Per Calcinaia, sette notizie con misure risultano `unresolved` perché nessuna ha una fine di validità sostenuta, e una è marcata come riferita da una misura successiva. Le quattro più vecchie della finestra recente sono state riscaricate nello stesso controllo. Tutti i controlli successivi delle fonti attive sono completi.
- **Limiti:** nessuna misura ha oggi una fine nota, quindi gli stati `ongoing` e `ceased` non sono ancora osservati su dati reali. Le notizie usciranno dai ricontrolli al compimento dei 90 giorni, salvo revoche collegate.
- **Evidenza:** comando `source-tracked-targets`, sezione "Documenti seguiti" e registro privato `target-state-20261021`.

### CLN-034 — Target ritirati non bloccano più il controllo

- **Data e ambito:** 2026-10-21; `calcinaia-municipal` e fonti attive del development dopo l'adozione della change `handle-withdrawn-unavailable-targets`.
- **Comportamento verificato:** un URL 404/410 uscito dagli elenchi completi, senza riferimenti espliciti né misure ricavate, è classificato ritirato e non rende incompleto il controllo; i controlli ne registrano il numero. I sei URL di Calcinaia esclusi in precedenza risultano esclusi nell'elenco CLI e amministrativo. Il primo giro dopo l'adozione è completo per tutte le otto fonti attive; per Livorno sblocca un ritardo di due settimane (LIV-012 nella [guida di Livorno](049009-livorno.md)).
- **Limiti:** la protezione delle misure si basa sulle misure di dominio ricavate (CLN-033); un documento non ancora interpretato non è protetto. Nuove decisioni passano dal pannello o dalla CLI, non da SQL manuale.
- **Evidenza:** registro privato `withdrawn-targets-20261021`; [procedura target indisponibili](../../../operations/acquisition-recovery.md).

### CLN-033 — Stato misura e riferimenti dei target non alimentati

- **Data e ambito:** 2026-10-21; target tracciati di `calcinaia-municipal` e delle altre fonti del development.
- **Osservazione confermata:** tutti i target ispezionati hanno stato misura `none`, rilevanza `unknown` e nessun riferimento esplicito, anche per avvisi con un'attivazione COC estratta. Il codice non aggiorna questi campi dopo classificazione ed estrazione.
- **Conseguenza:** la condizione "nessuna misura aperta" delle disposizioni manuali precedenti (CLN-031, CLN-032) era soddisfatta per costruzione; le misure di quei casi erano state verificate separatamente sul dominio. Il piano di revisione non mantiene automaticamente i documenti vecchi con misure in corso.
- **Intervento:** la change `handle-withdrawn-unavailable-targets` protegge i target con misure di dominio ricavate da qualunque versione conservata e richiede una conferma esplicita per escluderli. La change `maintain-target-measure-state` ricava stato misura, rilevanza e riferimento a ogni controllo, riporta nei ricontrolli le notizie vecchie con misure in corso o dalla fine ignota entro il limite e usa lo stato aggiornato per la protezione dei target ritirati; la conferma per le esclusioni resta per qualunque misura ricavata.
- **Prossima verifica:** adozione verificata in CLN-035; osservare le notizie che superano il limite di 90 giorni.
- **Evidenza:** registro privato `calcinaia-stale-404-20261021`.

### CLN-032 — URL rinominati e controllo fallito per una settimana

- **Data e ambito:** 2026-10-21; `calcinaia-municipal`, configurazione attiva, sezioni Notizie, Avvisi e Comunicati, development.
- **Osservazione confermata:** dal 14 ottobre ogni controllo terminava con `source_http_error`. Gli elenchi venivano attraversati e le pubblicazioni nuove acquisite ed elaborate, ma tre target restavano 404 senza disposizione: `volontari-azione-il-mc-donalds-e-lambiente`, `allerta-meteo-martedi-20-ottobre` e `successi-del-circolo-scherma-arno-alle-prove-regionali-2026`. Per i primi due sono elencati e raggiungibili gli URL [volontari-azione-con-mc-donalds-lambiente](https://www.comune.calcinaia.pi.it/novita/volontari-azione-con-mc-donalds-lambiente) e [aggiornamento-allerta-meteo-martedi-20-e-mercoledi-21](https://www.comune.calcinaia.pi.it/novita/aggiornamento-allerta-meteo-martedi-20-e-mercoledi-21); per il terzo nessun candidato è stato individuato. Nessuna equivalenza è affermata.
- **Revisione:** i tre URL restituivano ancora 404 ed erano assenti da tutte le 14 pagine configurate e dalle pagine Notizie oltre il limite fino alla 15; nessun riferimento esplicito, misura aperta o misura locale estratta. Il canale Cittadino Informato, con un'interruzione temporanea il 20 ottobre, era nuovamente completo.
- **Intervento verificato:** tre disposizioni `exclude_stale_unavailable` esatte per fonte, configurazione e URL, con transazione protetta e backup preliminare. Il controllo successivo è completo e senza codice di errore; il ritardo segnalato dalle notifiche risulta chiuso. Originali, storico dei 404 e controlli falliti sono conservati.
- **Interpretazione osservata:** gli avvisi del 19–20 ottobre sono classificati rilevanti e l'estrazione non produce misure. Il testo dell'aggiornamento rilancia l'allerta gialla regionale e le norme di comportamento, senza misure comunali dichiarate; l'esito è coerente ma non certifica la correttezza dell'intero corpus.
- **Limiti e prossima verifica:** la sezione Notizie supera le 10 pagine attraversate; la finestra recente resta coperta, ma la completezza oltre il limite non è verificata. Nuovi URL rinominati riprodurranno il fallimento finché il trattamento resta manuale. Accettazione invariata nel coverage tracker.
- **Evidenza:** registro privato `calcinaia-stale-404-20261021`; [procedura target indisponibili](../../../operations/acquisition-recovery.md).

### CLN-031 — Recupero ordinario e tempi COC con fine ignota

- **Data e ambito:** 2026-10-07; sezioni dichiarate e avviso COC di Calcinaia, con verifiche sintetiche e sviluppo delimitato.
- **Osservazione confermata:** l'URL obsoleto è escluso attraverso la disposizione esatta revisionata; il controllo ordinario successivo è completo. L'URL corretto rimane un originale separato, senza equivalenza presunta.
- **Software verificato:** una relazione all'inizio dell'allerta non può diventare `valid_until`; l'anno di un inizio esplicito senza anno richiede una data di pubblicazione attribuibile con lo stesso giorno/mese e giorno della settimana valido. La fine resta ignota.
- **Comportamento verificato:** recupero OCR e classificazione dei due originali con lo stesso manifesto; lotto delimitato completato con evidenze letterali validate. La proiezione corrente del COC conserva apertura del 7 ottobre alle 17.00 Europe/Rome e fine ignota; i confini API/MCP precedenti/successivi mostrano le rispettive interpretazioni. La nuova scansione delle sezioni conserva tutti gli avvisi della finestra e non rileva classificazioni fallite. Le precedenti interpretazioni e gli errori sono conservati.
- **Limiti e prossima verifica:** la composizione dell'elenco live può cambiare: sono verificati sia il perimetro iniziale sia quello finale, senza cancellare gli originali non più elencati. Luogo/fine COC non dichiarati e completezza di pubblicazioni esterne alle sezioni restano indeterminati; il recupero non stabilisce correttezza semantica generale o accettazione.
- **Evidenza:** task 32 e registro privato `PROCESSING-REPAIR-20261007`; accettazione nel coverage tracker.

### CLN-030 — Avviso corrente estratto, validità e controllo ancora parziali

- **Data e ultima verifica:** 2026-10-07; sezioni ufficiali configurate, avviso corrente, target indisponibili, risultati ordinari e situazione development.
- **Ambito e conoscenza:** solo Calcinaia `050004`, avviso del 7–8 ottobre e finestra delle sezioni dichiarate. L'attivazione del COC è estratta e proiettata; l'espressione esplicita delle 17.00 del 7 ottobre resta senza validità risolta. L'elaborazione riuscita non certifica quindi la correttezza temporale.
- **Osservazione confermata:** l'URL degli scrutatori contenente `delalbo` restituisce 404, mentre quello contenente `dellalbo` è disponibile e acquisito. Il target precedente resta nel piano con tentativi differiti e contribuisce al controllo complessivo fallito. Non dedurre perdita di tutti i documenti né sostituzione automatica dei due URL.
- **Intervento:** sola diagnosi, nessuna esclusione, riavvio o rielaborazione. Le classificazioni con citazioni non valide restano rifiutate; la raccolta della piattaforma non risolve questi esiti della primaria.
- **Evidenza:** [avviso corrente](https://www.comune.calcinaia.pi.it/novita/allerta-meteo-mercoledi-7-e-giovedi-8-ottobre), [nuovo percorso degli scrutatori](https://www.comune.calcinaia.pi.it/novita/apertura-lanno-2026-dellalbo-scrutatori-e-presidenti-di-seggio-elettorale), registro privato `LATEST-PROCESSING-20261007`; [procedura target indisponibili](../../../operations/acquisition-recovery.md).
- **Limiti e prossima verifica:** revisionare il target storico e la decorrenza del COC, preservando l'evidenza e il termine non dichiarato; correggere e rivalutare le interpretazioni fallite nel perimetro ordinario. Nessun completamento dei task di completezza o accettazione dichiarato.

### CLN-028 — Preparazione della raccolta ordinaria della piattaforma

- **Data:** 2026-10-04, decisione dell'operatore, codice e prove sintetiche.
- **Ambito:** Calcinaia `050004`; fonte piattaforma distinta dalla primaria, finestra di visualizzazione dal 4 settembre e rischi oggi/domani.
- **Osservazione:** il nuovo controllo diretto della piattaforma trova allegati PDF sul percorso comunale `/sites/default/files/`, inclusi gli atti già mancanti nel perimetro più ampio. Le dipendenze richiedono un permesso esterno delimitato e validazione, non un filtro più stretto che le eviti.
- **Intervento:** worker periodico, controparti conservate e ricevute di confronto implementati; test sintetici verificano confini, edizioni letterali, conflitti, recuperi e storico. Attivazione ordinaria ancora da verificare.
- **Evidenza e prossima verifica:** `CIN-CONTINUOUS-20261004`; completare preview e adozione, verificare intervalli effettivi e ricevute reali. Non accettare le fonti né risolvere date comunali per inferenza.


### CLN-027 — Matrice live e interpretazioni recenti ancora pendenti

- **Data e ultima verifica:** 2026-10-04; elenchi ufficiali HTTP, configurazione e intervalli effettivi development, PostgreSQL e quattro pagine API sulla stessa vista salvata.
- **Ambito:** sezioni Notizie/Avvisi/Comunicati, confronto separato con `/novita`, finestra delle date di elenco 2026-09-04–2026-10-04; API della piattaforma con diverso filtro sulle date di visualizzazione.
- **Osservazione confermata:** quattordici pagine delle tre sezioni espongono 286 URL, tutti nel tracker. I 57 avvisi recenti hanno originali completi; 43 risultano `supported`, quattordici `not_processed`. Tredici job falliscono per citazioni non valide; un risultato indeterminato conserva contenuto richiesto incompleto. I 799 URL aggiuntivi dell'elenco generale non appartengono alla finestra recente osservata. Gli otto URL delle sezioni senza originale sono più vecchi della finestra e senza eccezioni attive nel tracker; non sono omissioni recenti dimostrate.
- **Canale aggiuntivo:** referral e identità API Calcinaia confermati, 36 comunicazioni nel filtro di visualizzazione esaminato. Nessuna fonte della piattaforma registrata nel development ordinario; la vecchia motivazione documentale di esclusione resta nella configurazione primaria ma non reintroduce il gate superato da CLN-012.
- **Intervento:** audit in sola lettura verificato; pubblicata la [matrice con criteri di chiusura](../../../operations/calcinaia-coverage.md) e aggiunti i task 31.1–31.5. Nessuna fonte, interpretazione, job o accettazione modificata. Backup/ripristino rinviati su richiesta dell'operatore, con requisiti di produzione conservati.
- **Evidenza:** registro privato `CLN-COVERAGE-20261004`, con originali degli elenchi, inventari, risposte e manifest. Readiness/runtime development verificati; nessun nuovo confronto MCP, readback degli oggetti o revisione semantica dell'intero corpus attribuito a questo audit.
- **Prossima verifica:** correzione delimitata delle citazioni/contenuti e nuove esecuzioni ordinarie, ricerca delle controparti della piattaforma, atti necessari e accettazione. Il precedente 14/14 rimane valido nel suo corpus; non certifica questi quattordici documenti recenti pendenti.

### CLN-023 — Ambiti indipendenti e revisioni correttive

- **Data:** 2026-10-04.
- **Ambito:** clausola positiva completa dei divieti mantenuti, stessa versione primaria e campagna MVP.
- **Osservazione confermata:** il provider può raggruppare più luoghi in un solo divieto; il replay conserva quattro ambiti letterali con v26.
- **Correzione verificata:** integrazione delimitata dalle preposizioni ripetute, senza date di pagina; evidenze e tempi distinti esistenti conservati. La vista corrente sceglie l’ultima estrazione ordinaria proiettata della stessa versione; lo storico resta interrogabile.
- **Audit:** revisioni correttive solo su fallimenti/irrisolti nello stesso ambito, con motivo, autore ed evidenza più recente. Link e valutazioni precedenti immutabili; catene ammesse, biforcazioni rifiutate.
- **Evidenza:** test unit/race e PostgreSQL, replay privato `TOSCANA-TRIAL-CLOSURE-20261004`; [stato](../../../operations/toscana-readiness.md#correzioni-preparate-per-la-93).
- **Prossima verifica:** adozione, risultato ordinario e valutazione della campagna; accettazione separata.

### CLN-022 — Recupero live riuscito e omissione distinta dal replay

- **Data e ultima verifica:** 2026-10-04; worker development, PostgreSQL, API/MCP con client SDK e rivalutazione delle due campagne. Nessun nuovo fetch delle fonti richiesto dal recupero; nuove inferenze sui testi conservati.
- **Ambito e conoscenza:** due versioni selezionate di `calcinaia-municipal`, riapertura parziale ed eccezione delle strade. Classificazione, estrazione e linking completati; audit idempotente, marker e risultati precedenti invariati. La nuova estrazione conserva un solo ambito di divieto invece dei quattro revisionati: tre omissioni confermate nel perimetro del confronto.
- **Intervento verificato:** adozione della revisione pulita e migrazione additiva; storico e viste salvate conservati, riapertura con citazione e tempi indeterminati, eccezione distinta, API/MCP equivalenti anche in paginazione, isolamento da Cascina. Registrata una regressione fallita con lo stesso contratto e controlli riusati attribuiti, conservando il successo del replay e i fallimenti precedenti.
- **Evidenza:** [esito operativo](../../../operations/municipal-interpretation.md#esito-del-recupero-live), task 29.3 e registro privato `CLN-CONTINUATION-20261004`. Le campagne rivalutate restano `extended`; controlli delle fonti conservati e produzione ferma.
- **Prossima verifica:** correggere e rivalutare la completezza dei distinti ambiti nella nuova risposta; completare confronti degli originali/allegati, prove di errore e ritardi delle campagne. Nessuna accettazione o chiusura di 9.3/10.1.

### CLN-021 — Recupero selettivo con audit delle interpretazioni archiviate

- **Data e ultima verifica:** 2026-10-04; archivio e regressioni development, test sintetici e PostgreSQL isolato; nessun nuovo fetch delle fonti per questo intervento.
- **Ambito e conoscenza:** `calcinaia-municipal`, casi conservati di riapertura ed eccezione. Il worker ordinario li esclude perché le versioni sono archiviate, anche se richieste dal reprocessing. La rivalutazione di CLN-020 passa 14/14 con lo stesso contratto, conservando il fallimento precedente e dichiarando il riuso delle risposte dei provider.
- **Intervento:** l’operatore sceglie un recupero selettivo con audit. I task 29.1/29.2 implementano richiesta privata per versioni esatte, revisione attiva, evidenza conservata e ultime regressioni riuscite. Archivi, job, tentativi e risultati precedenti restano conservati; la deroga è limitata alla nuova selezione e ai discendenti validati.
- **Verifica:** rifiuti atomici, retry e recupero da outage della coda, audit immutabile, classificazione/estrazione del runner, ammissione dei discendenti ed esclusione del lavoro ordinario. [Procedura](../../../operations/municipal-interpretation.md#recupero-selettivo-delle-versioni-archiviate); evidenza privata `CLN-CONTINUATION-20261004`.
- **Seguito:** CLN-022 verifica adozione, recupero live 29.3, risultati persistenti, viste storiche API/MCP e rivalutazione delle campagne; registra l’omissione della nuova risposta. Questo intervento non conclude 9.3/10.1 o l’accettazione.


### CLN-020 — Riapertura parziale e luoghi tipografici nel replay

- **Data e ultima verifica:** 2026-10-04; risposte e testo del caso conservato, senza nuovo fetch o chiamate ai modelli.
- **Ambito e conoscenza:** `calcinaia-municipal`, comunicazione primaria di monitoraggio del territorio; confermata la perdita del luogo per differenza di apostrofo fra valore del modello e citazione canonica. Il successivo conflitto noto/sconosciuto bloccava il merge completo. Il modello usava inoltre un aggiornamento generico per la riapertura esplicita.
- **Intervento:** applicato nel checkout e verificato nel replay/parser e con fixture sintetiche PostgreSQL. La grafia contigua originale viene conservata prima del controllo dell'ambito; una formula positiva delimitata di riapertura già avvenuta conserva il proprio soggetto e la citazione. Tempi della precedente chiusura o della pagina non datano la riapertura. Catalogo di estrazione v25/logica v20, con percorso legacy preservato.
- **Verifica:** una riapertura, due chiusure, quattro divieti e un'attivazione del COC; conflitto temporale dell'altro caso ed eccezione delle strade liberate conservati. Prove negative per negazioni, ipotesi, futuro, citazioni, intestazioni e solo contesto. Evidenza privata `CLN-PARTIAL-REOPEN-20261004`; [procedura e limiti](../../../operations/municipal-interpretation.md).
- **Prossima verifica:** adozione e rielaborazione selezionata del percorso ordinario, confronto persistente/API-MCP e rivalutazione delle campagne. Supera il fallimento tecnico riportato da CLN-016 nel perimetro del replay; non dichiara risolta la completezza del corpus, non sostituisce i report live e non conclude 9.3/10.1 o l'accettazione.

### CLN-017 — Integrazione ordinaria delle misure verificata in development

- **Data e ultima verifica:** 2026-10-03; codice, fixture sintetiche PostgreSQL e controllo HTTPS API/MCP sul servizio development.
- **Ambito e conoscenza:** comportamento verificato per estrazioni primarie complete e recupero delimitato di risultati conservati; supera la lacuna tecnica di CLN-007 nel perimetro provato.
- **Intervento e verifica:** proiezione con binding atomico e ripetizione idempotente, esclusione delle valutazioni e sospensioni, storico senza retrodatazione, evidenze e soggetto consultabili. La provenienza configurata alimenta una valutazione separata senza sostituire esiti espliciti. Pubblicazione manuale e controlli delle fonti sono preservati. API/MCP concordano; paginazione e isolamento di un altro comune verificati. Corretto anche il conflitto dei cataloghi locali fra revisioni, conservando le configurazioni storiche; worker riavviati con successo.
- **Limiti e prossima verifica:** recupero senza nuove chiamate ai modelli; un falso positivo non meteo individuato nel campione è escluso dal replay e conservato nell’evidenza privata. Questo non risolve tutti i falsi positivi futuri, la completezza comunale, la riapertura parziale o l’interpretazione grafica CFR. Accettazione pending nel coverage tracker. Procedura di [pubblicazione development](../../../operations/development-publication.md).


### CLN-016 — Revisione delegata e trial con visibilità revocata

- **Data e ultima verifica:** 2026-10-03; originali conservati, codice corrente e prova development delimitata.
- **Conoscenza:** confermata nel perimetro delle evidenze.
- **Osservazione:** Revisione documentale eseguita dall’assistente su delega esplicita dell’operatore. L’ordinanza distingue chiusure, divieti e sospensione didattica; il conflitto agosto/settembre della pagina resta irrisolto. Le date di pubblicazione non provano l’edizione dell’atto. Il confronto dei due avvisi sui lavori usa la validità letterale presente in entrambi, mantenendo distinta la dipendenza mancante del canale piattaforma.
- **Intervento e verifica:** task 26.5/26.6 completati con ricevute corrette, API/MCP equivalenti, trial development su dati separati e rollback della visibilità Calcinaia. Le ricevute precedenti e gli storici restano conservati; gli altri comuni non sono abilitati. Registro privato `CIN-TRIAL-20261003-01`.
- **Limiti e prossima verifica:** il caso lavori stradali è tecnico, non meteo. Il replay corrente conserva le strade liberate e il conflitto temporale, ma fallisce il merge della riapertura parziale; CLN-007 non è risolto né distribuito. Accettazione pending nel coverage tracker.


### CLN-015 — Acquisizione e verifica delimitate in development

- **Data e ultima verifica:** 2026-10-03, controlli HTTP, originali conservati e ricevute persistenti su servizi development con dati dedicati.
- **Ambito:** una pagina Notizie comunale e 24 documenti, confronto di un avviso locale con il dettaglio della piattaforma selezionato, PDF richiamato dalla pubblicazione primaria; nessuna traversata completa di tutte le sezioni.
- **Conoscenza:** comportamento confermato nel campione. **Intervento:** prova della 26.2 completata; nessuna attivazione delle fonti del trial, controlli e container esistenti preservati.
- **Osservazione ed evidenza:** la primaria locale viene acquisita indipendentemente e produce una sola misura dai campi sostenuti. Il rilancio resta non comparabile, con dipendenza comunale esterna non consentita nel contratto della piattaforma; il PDF è conservato e validato dalla primaria. Date di pubblicazione diverse non provano equivalenza di edizione o validità. Il controllo CFR è non applicabile alla misura locale. Ricevute, errori sintetici e limiti nella [procedura](../../../operations/cittadino-informato.md#prova-completa-in-development--task-262); registro privato `CIN-DEV-20261003-01`.
- **Conseguenza e prossima verifica:** completa la prova runtime dell’ingresso separato di CLN-014. L’assenza dal perimetro temporale riuscito non è assenza dall’intera piattaforma; la finestra più ampia fallita resta incompleta. CLN-007, interpretazione/autorità dell’atto, valutazione estesa 26.5, adozione 26.6 e accettazione restano separati.

### CLN-014 — Proiezione con riscontro primario implementata

- **Data e ultima verifica:** 2026-10-03, codice e fixture sintetiche/PostgreSQL isolato; nessun nuovo confronto di avvisi reali di Calcinaia.
- **Ambito:** ingresso programmatico di verifica per il Comune selezionato, misure locali e fasi operative distinte dai rilanci regionali.
- **Conoscenza:** comportamento software confermato nei casi provati. **Intervento:** 26.4 implementato e testato; nessun cambiamento al runtime live o all’accettazione.
- **Osservazione ed evidenza:** i campi vengono ricavati dagli originali/versioni posseduti, inclusi atti PDF con OCR completo; ricevute dei tre ruoli e ammissione atomica da valori comunali, senza obbligo di allerta regionale. Ripetizioni riusano la misura; revisioni e ritorni conservano lo storico e la selezione per conoscenza. [Procedura](../../../operations/cittadino-informato.md#verifica-persistente-e-ammissione--task-264) e [test](../../../../internal/backend/domain/verification_integration_test.go).
- **Conseguenza e prossima verifica:** crea il percorso di proiezione verificata richiesto dalla 26.4, separato dal worker generico diagnosticato in CLN-007. Eseguire 26.2 con originali reali in development; 26.5/26.6 verificano valutazione estesa e successiva adozione programmata. Nessuna copertura o pubblicazione dedotta dai test.

### CLN-013 — Acquisizione Cittadino Informato delimitata verificata

- **Data e ultima verifica:** 2026-10-03, implementazione, fixture sintetiche/PostgreSQL isolato e due controlli HTTP.
- **Ambito:** canale aggiuntivo Calcinaia, ISTAT `050004`, aggiornamenti del pubblicatore comunale selezionato e rischi oggi/domani.
- **Conoscenza:** confermato nel perimetro verificato. **Intervento:** codice applicato e verificato in isolamento; nessuna modifica o attivazione della fonte live.
- **Osservazione ed evidenza:** originali API JSON e link pubblici separati; date di pubblicazione/visualizzazione conservate con significati distinti, controlli di paginazione, dipendenze e retry. La ripetizione invariata riusa le versioni. [Procedura e test](../../../operations/cittadino-informato.md); evidenza privata `CIN-ACQUIRE-20261003-01`.
- **Conseguenza e prossima verifica:** aggiorna lo stato tecnico di CLN-011 e completa 26.3; i candidati rimangono pending. Implementare confronti persistenti e ammissione in 26.4, compreso il collegamento al dominio municipale di CLN-007, prima di chiudere 26.2.

### CLN-001 — Il canale secondario non dimostra la copertura primaria

- **Data:** consolidamento 2026-10-02; data originaria non disponibile.
- **Ultima verifica:** 2026-10-02, documentale sulla specifica e sul coverage tracker.
- **Ambito:** `calcinaia-municipal`, canali primario e secondari.
- **Conoscenza:** confermato come regola di progetto. **Intervento:** non necessario per questa documentazione.
- **Osservazione:** la specifica assegna al sito comunale il ruolo primario e limita l'uso dei canali secondari.
- **Evidenza:** [perimetro comunale nella specifica](../../../../openspec/changes/define-toscana-alert-service/specs/official-source-ingestion/spec.md).
- **Conseguenza:** una discrepanza del canale secondario avvia una verifica sulla fonte primaria, senza inventare misure o completezza.
- **Prossima verifica:** confrontare campioni, sezioni e periodo del prossimo percorso di accettazione.

### CLN-002 — Un documento indisponibile richiede revisione prima dell'esclusione

- **Data:** consolidamento 2026-10-02; data originaria non disponibile.
- **Ultima verifica:** 2026-10-02, documentale sulla procedura.
- **Ambito:** target municipali 404/410; non è un'autorizzazione a escludere un URL specifico.
- **Conoscenza:** confermato. **Intervento:** procedura applicabile, decisione sul target separata.
- **Osservazione:** la procedura richiede revisione degli elenchi e dei riferimenti prima di escludere uno specifico target indisponibile.
- **Evidenza:** [recupero dell'acquisizione](../../../operations/acquisition-recovery.md).
- **Conseguenza:** conservare gli errori e valutare presenza negli elenchi, riferimenti e misure prima della disposizione.
- **Prossima verifica:** nuova acquisizione completa dopo la decisione; dettagli operativi nel registro privato.

### CLN-003 — Verificare gli originali oltre all'esito del controllo

- **Data:** 2026-10-02. **Ultima verifica:** 2026-10-02, codice e ricontrollo operativo privato.
- **Ambito:** `calcinaia-municipal`, raccolta programmata delle sezioni configurate; dettagli dell'ambiente e della revisione nel registro privato.
- **Conoscenza:** confermato come criterio diagnostico. **Intervento:** verifica eseguita, nessuna correzione applicata.
- **Osservazione:** conteggio degli elenchi, target scoperti e documenti acquisiti descrivono fasi diverse; la presenza degli originali va controllata nelle versioni e negli oggetti conservati.
- **Evidenza:** [collector](../../../../internal/backend/acquisition/preview.go), [store documenti](../../../../internal/backend/documents/store.go) e [procedura di recupero](../../../operations/acquisition-recovery.md); esiti dettagliati privati.
- **Conseguenza:** un ricontrollo riguarda il perimetro effettivo e non completa l'accettazione o la copertura dei canali secondari di CLN-001.
- **Prossima verifica:** proseguire l'osservazione delle sezioni e confrontare pubblicazioni note e allegati necessari nel trial.

### CLN-004 — Distinguere dati interni e situazione API pubblicabile

- **Data:** 2026-10-02. **Ultima verifica:** 2026-10-02, codice e diagnosi operativa in sola lettura.
- **Ambito:** situazione del comune `050004`, fonte `calcinaia-municipal` e prodotti regionali applicabili; dettagli dell'ambiente nel registro privato.
- **Conoscenza:** confermato come criterio diagnostico. **Intervento:** verifica eseguita; nessuna correzione o attivazione applicata.
- **Osservazione:** la query restituisce separatamente mapping, provvedimenti, fasi, prodotti regionali e copertura. I filtri pubblici possono escludere dati esistenti nelle viste private; la copertura segnala l'accettazione pendente indipendentemente dall'esito dei controlli di acquisizione. Gli array vuoti non sono uno stato sintetico di assenza di allerte.
- **Evidenza:** [query di situazione](../../../../internal/backend/publicquery/query.go), [visibilità pubblica](../../../../internal/backend/publicquery/administrative.go), [stati di copertura](../../../../internal/backend/publicquery/store.go); riferimento operativo privato `SITUATION-20261002-01`.
- **Conseguenza:** distinguere un dato non pubblicabile da un fatto non consolidato o da una dichiarazione ufficiale di assenza di criticità; una fonte comunale pendente non determina da sola la disponibilità dei prodotti regionali.
- **Prossima verifica:** completare i controlli e l'accettazione separati delle fonti e verificare la rappresentazione dell'indisponibilità nell'API prima di dichiarare uno stato comunale corrente.
- **Collegamenti:** TOS-005, [specifica di accesso pubblico](../../../../openspec/changes/define-toscana-alert-service/specs/public-alert-access/spec.md), [task 7.3 e 10.1](../../../../openspec/changes/define-toscana-alert-service/tasks.md).

### CLN-005 — Il recupero non sostituisce la rivalutazione della regressione

- **Data:** 2026-10-02. **Ultima verifica:** 2026-10-02, inventario del registro operativo, report delle campagne e test su PostgreSQL isolato.
- **Ambito:** precollaudo della fonte `calcinaia-municipal`; casi ed esiti specifici restano nel dossier privato.
- **Conoscenza:** confermato come vincolo diagnostico. **Intervento:** precollaudo e valutazioni registrati; rivalutazione reale e accettazione ancora da completare.
- **Osservazione:** una regressione fallita impedisce l'accettazione finché una nuova esecuzione dello stesso contratto documenta la correzione e passa. Il confronto deve includere discovery, omissioni negli aggiornamenti e affermazioni temporali non supportate, distinguendo casi reali e simulazioni.
- **Evidenza:** [contratto di valutazione](../../../../internal/backend/evaluation/report.go), [vincolo sulle regressioni](../../../../internal/backend/registry/regression.go), [test persistente del blocco e della rivalutazione](../../../../internal/backend/registry/regression_integration_test.go). Riferimento privato `ACCEPTANCE-PRECHECK-20261002-01`.
- **Conseguenza:** non marcare una regressione superata sulla base del solo deployment o della classificazione riuscita; non inserire un'accettazione con attestazioni prive di evidenza.
- **Prossima verifica:** recuperare o ricostruire il corpus con esiti attesi revisionati, completare la rivalutazione e i confronti del trial, poi verificare l'accettazione e l'abilitazione separate.
- **Collegamenti:** CLN-003, CLN-004, TOS-006 e [task 9.3, 10.1 e 24](../../../../openspec/changes/define-toscana-alert-service/tasks.md).

### CLN-006 — Scelta comunale di pubblicazione per development

- **Data:** 2026-10-02. **Ultima verifica:** 2026-10-02, fixture, PostgreSQL isolato, controllo nativo nel browser e confronto API/MCP in development; dettagli operativi conservati separatamente.
- **Ambito:** Pubblicazione manuale di Calcinaia in development.
- **Conoscenza:** comportamento implementato; non certifica accettazione reale. **Intervento:** controlli separati per ambiente e comune.
- **Osservazione:** un operatore può pubblicare dati comunali conservati e fatti regionali applicabili senza completare le verifiche di produzione. La scelta non si estende agli altri comuni della stessa zona, non cambia l’accettazione né autorizza copie pubbliche. Revoca e cambio di ambito fanno scadere le viste API/MCP conservate.
- **Evidenza:** [controlli operativi](../../../operations/development-publication.md) e [specifica pubblica](../../../../openspec/changes/define-toscana-alert-service/specs/public-alert-access/spec.md#requirement-manual-municipality-publication-in-development).
- **Conseguenza:** in development dati consultabili possono accompagnare `public_state=pending` e `development_publication=true`; nessuna misura locale o colore regionale viene dedotto per colmare dati mancanti.
- **Prossima verifica:** usare i controlli separati per la consultazione di sviluppo; completare le revisioni e le rivalutazioni registrate prima della pubblicazione verificata in produzione.

### CLN-007 — Estrazioni conservate senza proiezione comunale nella situazione

- **Data:** 2026-10-03. **Ultima verifica:** 2026-10-03, codice, database e API development in sola lettura; nessuna nuova acquisizione o inferenza avviata.
- **Ambito:** estrazioni di `calcinaia-municipal`, dominio comunale e situazione API del comune `050004`.
- **Conoscenza:** confermato sul percorso esaminato. **Intervento:** diagnosi registrata; collegamento e rappresentazione dei documenti pendenti da implementare e validare.
- **Osservazione:** `extraction.Store.Put` conserva risultati, misure candidate ed evidenze nelle tabelle di estrazione senza alimentare le tabelle del dominio lette da `measures` e `phases`. I metodi di inserimento del dominio esistono, ma non sono collegati al salvataggio delle estrazioni. La situazione costruisce i documenti da attenzionare soltanto dagli avvisi delle misure già restituite. La copertura comunale in development conserva inoltre lo stato iniziale `not_processed` con motivazione di accettazione pendente, senza riassumere le estrazioni interne.
- **Evidenza:** [salvataggio estrazioni](../../../../internal/backend/extraction/store.go), [store del dominio](../../../../internal/backend/domain/store.go), [query dei fatti](../../../../internal/backend/publicquery/facts.go), [situazione e ricerca documenti](../../../../internal/backend/publicquery/query.go), [copertura](../../../../internal/backend/publicquery/store.go). Conteggi, versioni e risposte development restano nel registro privato `SITUATION-20261003-01`.
- **Conseguenza:** gli array vuoti non dipendono necessariamente dall'accettazione o dall'assenza di comunicazioni; estrazione riuscita e pubblicazione development non dimostrano una proiezione comunale completa. Un'attivazione estratta non determina automaticamente una fase operativa.
- **Prossima verifica:** collegare le estrazioni validate a una proiezione comunale versionata e idempotente, conservando evidenze, campi indeterminati e storico; verificare il percorso worker–dominio–API/MCP e un replay esplicitamente delimitato. Verificare anche documenti pendenti senza misure precedenti e qualità distinta dall'accettazione.
- **Collegamenti:** CLN-004, CLN-006 e [TOS-008](../README.md#tos-008--la-consultazione-in-development-non-completa-la-lettura-delle-mappe).

### CLN-008 — Sentinella secondaria prevista e raccolta attiva sono distinte

- **Data:** 2026-10-03. **Ultima verifica:** 2026-10-03, specifiche, codice e configurazione development in sola lettura; nessuna consultazione del sito secondario.
- **Ambito:** ruolo di Cittadino Informato per Calcinaia e perimetro del collector municipale.
- **Conoscenza:** confermato sul perimetro verificato. **Intervento:** diagnosi registrata; nessuna attivazione.
- **Osservazione:** proposta, design e specifica prevedono un confronto diagnostico secondario; il task storico 1.11 non dimostra un controllo continuativo corrente. La configurazione esaminata dichiara esclusione dell'acquisizione attiva in attesa delle condizioni di riuso e limita le sezioni ai tre elenchi del sito comunale. Il controllo del registro e degli originali conservati non ha individuato un canale acquisito del dominio secondario nell'ambiente esaminato.
- **Evidenza:** [specifica di acquisizione](../../../../openspec/changes/define-toscana-alert-service/specs/official-source-ingestion/spec.md), [design](../../../../openspec/changes/define-toscana-alert-service/design.md), [task storico](../../../../openspec/changes/define-toscana-alert-service/tasks.md). Riscontro operativo: registro privato `SITUATION-20261003-01`.
- **Conseguenza:** la presenza del nome nelle limitazioni non significa che il worker confronti periodicamente i due siti; il canale secondario non stabilisce misure, date o completezza senza riscontro primario.
- **Prossima verifica:** revisionare separatamente il perimetro e le condizioni del canale secondario, poi implementare/configurare e verificare il confronto diagnostico prima di dichiararlo operativo.
- **Collegamenti:** CLN-001 e CLN-007.

### CLN-009 — Riconoscimento istituzionale del canale di Calcinaia

- **Data:** 2026-10-03. **Ultima verifica:** 2026-10-03, consultazione web di fonti istituzionali e della presentazione della piattaforma; nessun collaudo continuativo o attivazione del collector.
- **Ambito:** referral comunale a `https://cittadinoinformato.it/calcinaia/` e collaborazione Regione Toscana–ANCI sul servizio.
- **Conoscenza:** confermato per il riconoscimento del canale; affidabilità operativa da misurare. **Intervento:** guida aggiornata; policy IWA invariata.
- **Osservazione:** la homepage comunale collega direttamente la pagina Calcinaia nella sezione dei siti tematici per allerte e piano di protezione civile; una comunicazione meteo del Comune invita a usare l'app. Regione e ANCI documentano il protocollo di collaborazione sul servizio. Queste evidenze sostengono il riconoscimento come canale istituzionale aggiuntivo, senza dimostrare esaustività, tempestività o la provenienza di ogni singolo messaggio.
- **Evidenza:** [homepage del Comune](https://comune.calcinaia.pi.it/), [comunicazione comunale](https://comune.calcinaia.pi.it/novita/allerta-meteo-giovedi-17-settembre), [notizia della Regione](https://www.toscana-notizie.it/-/l-app-cittadino-informato-si-rinnova-protocollo-d-intesa-tra-regione-e-anci), [conferma ANCI](https://ancitoscana.it/protezione-civile-anci-toscana-e-regione-toscana-siglano-un-protocollo-dintesa-per-lo-sviluppo-e-la-diffusione-dellapp-cittadino-informato/), [presentazione della piattaforma](https://cittadinoinformato.it/il-progetto/).
- **Conseguenza:** l'esclusione dalla raccolta attiva di CLN-008 non è una dichiarazione di fonte non autentica. Il riconoscimento istituzionale non completa l'accettazione tecnica né determina le condizioni di riuso.
- **Prossima verifica:** identificare l'emittente dei messaggi nel perimetro comunale e confrontare contenuti, date, aggiornamenti e omissioni con gli originali; verificare separatamente il contratto di acquisizione prima dell'attivazione.
- **Collegamenti:** CLN-001, CLN-008 e [specifica di acquisizione](../../../../openspec/changes/define-toscana-alert-service/specs/official-source-ingestion/spec.md).

### CLN-010 — Canale aggiuntivo pianificato con riscontro primario

Il precedente prerequisito documentale di questa voce è superato da CLN-012; le evidenze storiche restano conservate.

- **Data e ultima verifica:** 2026-10-03, decisione dell'utente, consultazione web delle condizioni e coerenza documentale.
- **Ambito:** Calcinaia come primo perimetro; altri comuni selezionati richiedono evidenze proprie.
- **Conoscenza:** requisito confermato; base di acquisizione/riuso da accertare. **Intervento:** pianificato, collector non attivato.
- **Osservazione:** il nuovo requisito estende il ruolo diagnostico: candidati verificati nei siti comunali/atti richiamati e, per rilanci regionali, nei prodotti CFR comparabili. Controlli indipendenti restano necessari; mancato riscontro e indisponibilità non diventano conflitti o assenza di allerte.
- **Evidenza:** [specifica aggiornata](../../../../openspec/changes/define-toscana-alert-service/specs/official-source-ingestion/spec.md#requirement-scoped-cittadino-informato-acquisition-and-primary-verification), [note della piattaforma](../../../fonti/piattaforme/cittadino-informato.md), [task 26](../../../../openspec/changes/define-toscana-alert-service/tasks.md). Registro privato `CIN-REVIEW-20261003-01`.
- **Conseguenza:** il riscontro primario non autorizza retroattivamente l'acquisizione e non completa accettazione o pubblicazione; originali e condizioni dei canali restano separati.
- **Prossima verifica:** task 26.2 per titolarità e base applicabile, poi implementazione, valutazione e trial delimitato. CLN-008 resta il riscontro datato del runtime precedente.

### CLN-011 — API candidata e presupposti ancora da chiudere

Il criterio documentale di chiusura di questa voce è superato da CLN-012; le osservazioni tecniche restano conservate.

- **Data e ultima verifica:** 2026-10-03, consultazioni HTTP delimitate del canale e dei riferimenti pubblicati; nessun polling o trattamento tramite provider.
- **Ambito:** pagina Calcinaia e relativo indice REST, ISTAT `050004`.
- **Conoscenza:** accessibilità tecnica e date del contenitore confermate; base del flusso e contratto degli avvisi da accertare. **Intervento:** revisione preliminare documentata; nessuna attivazione effettuata.
- **Osservazione:** l'indice dichiara route comunali per aggiornamenti e rischi. La risposta WordPress della pagina ha corpo vuoto e date 2017–2018, distinte dal bollettino 2026 nell'HTML. La privacy indica ANCI Toscana come titolare del trattamento, senza risolvere diritti sui singoli contenuti o sulla banca dati.
- **Evidenza:** [dossier del task 26.2](../../../fonti/piattaforme/cittadino-informato-review.md), scoperte CIN-004 e CIN-005 nelle [note della piattaforma](../../../fonti/piattaforme/cittadino-informato.md). Ricevute e originali nel registro privato `CIN-REVIEW-20261003-02`.
- **Conseguenza:** non usare date del contenitore per emissione/validità e non considerare l'API esposta come autorizzazione del flusso. CLN-010 resta un requisito pianificato; il task 26.2 non è concluso.
- **Prossima verifica:** accertare base applicabile o condizioni concordate per accesso ricorrente, originali, provider e risultati; poi collaudare il contratto tecnico e il trial Calcinaia previsto, mantenendo primaria comunale/CFR e copie pubbliche link-only.

### CLN-012 — Task 26.2 orientato al sistema di verifica multipla

- **Data e ultima verifica:** 2026-10-03, decisione dell’utente e verifica documentale; nessuna nuova acquisizione o verifica runtime.
- **Ambito:** Calcinaia `050004`, Comune/atti richiamati, Regione Toscana/CFR e cittadinoinformato.it.
- **Conoscenza:** nuovo criterio confermato; gate documentale precedente superato. **Intervento:** specifiche e checklist aggiornate; codice e trial ancora da eseguire.
- **Osservazione ed evidenza:** la [specifica](../../../../openspec/changes/define-toscana-alert-service/specs/official-source-ingestion/spec.md#requirement-scoped-cittadino-informato-acquisition-and-primary-verification) richiede confronti persistenti, esiti per campo e una verifica delimitata del percorso completo per chiudere 26.2; ottenere licenze, accordi o documentazione giuridica non è un prerequisito.
- **Conseguenza:** usare CFR per le affermazioni regionali e Comune/atto per le misure locali; registrare controlli non applicabili, indisponibili, mancati riscontri, non comparabilità e conflitti. Nessuna maggioranza fra rilanci o obbligo di presenza su tutti i canali; candidati senza sostegno primario restano diagnostici.
- **Prossima verifica:** implementare acquisizione 26.3 e confronti 26.4, poi chiudere 26.2 con ricevute del controllo development; completare 26.5/26.6 separatamente. Copie pubbliche link-only, copertura e accettazione restano distinte.
- **Collegamenti:** CIN-006 nelle [note della piattaforma](../../../fonti/piattaforme/cittadino-informato.md), [dossier aggiornato](../../../fonti/piattaforme/cittadino-informato-review.md).

### CLN-018 — Situazione API/MCP centrata su conclusioni e fonti

- **Data e ultima verifica:** 2026-10-03, test sintetici/PostgreSQL e risposta development HTTPS; nessuna nuova acquisizione richiesta dalla vista.
- **Ambito:** situazione di Calcinaia `050004`, fonti pubblicabili nel database operativo e conoscenza fissata; il trial separato di Cittadino Informato non è importato.
- **Conoscenza:** comportamento confermato nel perimetro provato. **Intervento:** presentazione applicata e verificata, task 28; raccolta e accettazione restano distinte.
- **Osservazione ed evidenza:** conclusioni, quattordici fatti regionali e sette misure comunali documentate, riferimenti deduplicati e tre sintesi; la piattaforma senza dati pubblicabili è dichiarata separatamente. Il backlog comunale produce un limite di completezza anziché centinaia di righe e ulteriori pagine. [Contratto e limiti](../../../backend/public-api-mcp.md#situation-response), [verifica development](../../../operations/development-publication.md#situazione-sintetica--3-ottobre-2026); registro privato `CLN-SUMMARY-20261003-01`.
- **Conseguenza e prossima verifica:** consultare i fatti per rischio/validità e gli endpoint documentali per dettagli; non considerare confermate in vigore le misure con date non determinabili e non trasformare l'assenza dei dati della piattaforma in assenza di avvisi. Accettazione, completezza municipale e raccolta continuativa rimangono da verificare.


### CLN-019 — Recupero del provider e pipeline ordinaria verificati

- **Data:** 2026-10-04. **Ultima verifica:** 2026-10-04, sonda autenticata, gate e ledger, risultati OCR e pipeline dei worker; nessuna nuova ricerca web della fonte.
- **Ambito:** originale e risorsa del job OCR storico revisionato e un avviso meteo comunale già conservato, nel solo perimetro della fonte `calcinaia-municipal`.
- **Conoscenza:** confermato sulle esecuzioni delimitate. **Intervento:** ripresa provider applicata e verificata; accettazione non completata.
- **Osservazione:** il rilancio storico già riuscito tramite fallback resta idempotente. Un canary selezionato completa il precedente run OCR remoto fallito; un altro caso ordinario completa classificazione, estrazione e linking senza nuovi rifiuti provider. Il primo caso di classificazione fallisce per citazione non conforme e rimane tale.
- **Evidenza:** [procedura e verifica](../../../operations/acquisition-recovery.md#verifica-del-recupero-provider--4-ottobre-2026); originali, pagine, job, tentativi e ricevute private `PROVIDER-RECOVERY-20261004`.
- **Conseguenza:** rimuove il blocco quota osservato nel periodo precedente, senza trasformare una citazione errata in prova valida o cambiare i controlli della fonte. Embedding e copertura integrale non sono certificati dal recupero.
- **Prossima verifica:** completare regressione e osservazione con confronti attribuibili, conservando i fallimenti e verificando l'accesso del provider nel tempo.
- **Collegamenti:** CLN-005, CLN-017 e CLN-018; task 13.8, 9.3 e 10.1.

### CLN-024 — Inciso di chiusura precedente nella riapertura

- **Data:** 2026-10-04.
- **Ambito:** riapertura completata del sottopasso nel caso conservato.
- **Osservazione confermata:** il worker v26 recupera quattro divieti ma produce anche una chiusura dall’inciso retrospettivo, con tempo di fine non sostenuto. La regressione fallita resta nel registro.
- **Correzione verificata:** v27 esclude solo la chiusura sostenuta dall’inciso nella frase di riapertura, conservando chiusure con evidenze operative indipendenti. Test di proprietà del core e tempi passano.
- **Evidenza:** registro privato `TOSCANA-TRIAL-CLOSURE-20261004`; [stato](../../../operations/toscana-readiness.md).
- **Prossima verifica:** nuovo risultato ordinario e valutazione della campagna.

### CLN-025 — Esito ordinario corretto e campagna completa

- **Data:** 2026-10-04.
- **Ambito:** recupero selettivo del caso primario conservato, worker ordinario v27 e campagna MVP.
- **Comportamento verificato:** una riapertura, due chiusure mantenute, quattro divieti con luoghi letterali distinti e COC attivo; nessun inciso retrospettivo o tempo di pagina trasferito.
- **Evidenza:** contratto invariato 14/14 con verifiche riusate attribuite; confronto effettivo API/MCP, paginazione, isolamento e confini storici. Revisioni correttive e precedenti risultati/archivi conservati, materiali privati `TOSCANA-TRIAL-CLOSURE-20261004`.
- **Campagna:** valutazione MVP `complete` dopo 239,94 ore, nove intervalli completi di 24 ore. La campagna interna mantiene i ritardi storici; controlli delle fonti e produzione sono conservati.
- **Conseguenza:** chiusura 9.3, senza accettazione o completamento 10.1.
- **Prossima verifica:** [sette gate rimanenti](../../../operations/toscana-readiness.md), in particolare collaudo 10.1.


### CLN-026 — Revisione del dossier e limiti del collaudo

- **Data e ultima verifica:** 2026-10-04, cinque gruppi API/MCP in development, evidenze conservate e test sintetici OCR/lifecycle; nessuna nuova ricerca del sito comunale.
- **Ambito:** Calcinaia `050004`, tre sezioni dichiarate e periodo della campagna MVP; conservati i risultati e fallimenti precedenti.
- **Comportamento verificato:** copertura e dettaglio documentale API/MCP equivalenti, storico precedente all'avvio esplicitamente incompleto; gate indipendenti dei quattro ambiti su PostgreSQL isolato. I confronti di paginazione, interpretazione e originali della 9.3 restano attribuiti come riusati.
- **Limiti:** ordinanza raster come simulazione dichiarata; canary remoto di due pagine su allegato non meteo come prova del provider, non accuratezza di tutte le scansioni. Date conflittuali e validità indeterminata conservate; tre sezioni non certificano tutto il Comune né raccolta continuativa dei canali aggiuntivi.
- **Evidenza:** [revisione MVP](../../../operations/mvp-acceptance-review.md), dossier e manifest privati `TOSCANA-ACCEPTANCE-101-20261004`.
- **Conseguenza:** conclusa la revisione 10.1, con accettazione reale pending e controlli delle fonti conservati. Le motivazioni storiche di configurazione non reintroducono il prerequisito documentale superato da CLN-012.
- **Prossima verifica:** registrare l'eventuale accettazione del perimetro revisionato con tutti i limiti; completare indipendentemente i gate operativi e di rilascio prima dell'attivazione pubblica ordinaria.


### CLN-029 — Canale Cittadino Informato attivo con confronti continuativi

- **Data:** 2026-10-04, solo development e ISTAT `050004`.
- **Ambito confermato:** fonte distinta, revisione 1; filtro API assoluto di visualizzazione dal `2026-09-04`, 36 avvisi, elenco e rischi oggi/domani. Gli allegati PDF sono selezionati esclusivamente sul dominio municipale nella directory revisionata.
- **Comportamento verificato:** preview completo, attivazione ordinaria, cadenza effettiva 600/1.800 secondi e confronti ogni minuto. Rilettura integra di 39 originali/versioni e 55 risorse, inclusi 16 PDF; ricevute immutabili su stato nuovo o modificato, senza proiettare candidati diagnostici.
- **Interfacce e isolamento:** API/MCP equivalenti sulla stessa vista; canale disponibile per Calcinaia e non raccolto per l'altro Comune verificato. Il cambio del perimetro invalida le viste precedenti come previsto dal contratto; i fatti primari al precedente confine di conoscenza restano invariati. Nessuna copia pubblica autorizzata.
- **Limiti osservati:** controparti mancanti o prive di edizione esplicita e metadati CFR mancanti impediscono corroborazione. I fallimenti di citazione nell'interpretazione ordinaria sono rifiutati; la raccolta completa non li risolve né completa la 31.2.
- **Evidenza:** [adozione](../../../operations/cittadino-informato.md#adozione-ordinaria-verificata--4-ottobre-2026), materiali privati `CIN-CONTINUOUS-20261004`. Primaria municipale e CFR mantengono raccolta/configurazioni indipendenti; produzione ferma, accettazione e abilitazione pubblica ordinaria separate.
- **Prossima verifica:** correzioni sostenute da evidenza, controparti ed esatta edizione degli atti, dossier e controlli dei gate rimanenti.
