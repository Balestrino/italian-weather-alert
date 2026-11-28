# Optional local Qwen fallback

The worker can select a separate local OpenAI-compatible chat configuration when
an eligible remote provider is held or its circuit is cooling down. It is disabled
by default and requires an explicit source list. A healthy remote provider, or an
available recovery probe, keeps preference. Authentication, quota, availability,
transport and rate-limit holds qualify; invalid evidence, schema errors and
storage failures do not initiate fallback.

## Evaluate the local server

Use a llama.cpp server with a Qwen3.5 chat model and structured JSON support.
Disable thinking for these tasks. For OCR, load the matching multimodal projector
and enable image input. Verify `/v1/models` and `/props`, then run the opt-in suite:

```sh
IWA_LOCAL_LLM_ENDPOINT=http://127.0.0.1:8081/v1/chat/completions \
IWA_LOCAL_LLM_MODEL=qwen3.5-9b-q8_0 \
go test -tags=llm ./internal/backend/inference -run TestLocalLLM -count=1 -v
```

Use a reachable endpoint and the model identifier accepted by your server. These
are real network calls using original synthetic Italian notices, production
prompts and strict evidence parsers. Ordinary `go test ./...` makes no such calls;
the live suite skips when endpoint/model variables are absent. The image test
checks vision capability and skips if unsupported; a skip does not establish OCR
acceptance. Optional `IWA_LOCAL_LLM_REVIEW_DIR` retains private request/response
captures; use an absolute path under ignored `.local/operations/`.

The local policy uses temperature 0, seed 42 and
`chat_template_kwargs.enable_thinking=false`. The configuration records this
policy and keeps a distinct prompt/model identity. Local classification tolerates
straight/typographic double-quote presentation while returning the exact contiguous
source quotation; invented or stitched evidence remains rejected. Local extraction
uses concise instructions for operative measures and explicit civil-protection
centre openings, independently versioned from the remote prompt. Sampling controls improve
repeatability; all output still has to pass the normal validators. Consult the
[llama.cpp server documentation](https://github.com/ggml-org/llama.cpp/blob/master/tools/server/README.md)
for model loading, multimodal projectors and OpenAI-compatible API behavior.

## Diagnose local request timeouts

Compare durable call receipts with `/metrics`, `/slots` and `/v1/models` on the
configured server. Calls ending at the configured HTTP deadline establish a
client timeout, not an HTTP rejection. Inspect prompt processing and generation
separately; OCR also requires image processing. Snapshot slot task IDs and token
progress over time, since occupied slots alone do not establish useful throughput.
Server work visible after application calls have ended needs investigation of
cancellation and other clients sharing that server.

Check GPU model/VRAM, actual GPU utilization and the server startup log's tensor,
projector, context-cache and compute-buffer placement. Model tensor size alone
does not describe total memory demand. A GPU name or slow API metrics cannot
prove CPU offloading, memory exhaustion or a hardware fault without host evidence.
Verify the loaded quantization, per-slot context and server parallelism as well
as worker count; a large context allocation can compete with model residency.

For a reviewed capacity trial, preserve current settings and compare a bounded
representative workload at one or two inference workers. Select a smaller
per-slot context only after checking full prompt, image and output requirements;
never truncate evidence to fit. Measure completion rate and useful throughput,
then set a timeout that covers measured work. Changing quantization/model requires
the ordinary output-contract evaluation. A timeout increase or job relaunch does
not establish server recovery; retain retry history and provider gates.

Distinguish current provider calls, queue attempts and historical job states.
Pre-claim provider deferral updates `available_at`, the last reason and
`updated_at` without making a model call or consuming an attempt. A recent
timestamp therefore does not establish a new execution. Separate archived
failures and older terminal failures from the latest completed jobs.

The local fallback shares one scope/model gate across OCR, classification,
extraction and linking. Repeated slow OCR failures can therefore pause text
work too. A healthy idle `/health` response does not verify completion of a
representative request. Inspect actual source-scoped OCR/interpretation reuse
and preflight selections: new HTML versions may queue the same unchanged PDF,
and the per-job retry ceiling does not bound calls across those versions.
Compare resource hashes and request hashes before proposing deduplication.
The 9 October follow-up records this pattern for the reviewed Livorno sample
in [LIV-010](../territori/09-toscana/comuni/049009-livorno.md).

## Configure development

Put reviewed settings in ignored `.local/development.env`:

```dotenv
IWA_LOCAL_FALLBACK_ENABLED=true
IWA_LOCAL_FALLBACK_ENDPOINT=http://local-server:8081/v1/chat/completions
IWA_LOCAL_FALLBACK_MODEL=qwen3.5-9b-q8_0
IWA_LOCAL_FALLBACK_SOURCES=calcinaia-municipal
IWA_OUTPUT_FIX_SOURCES=calcinaia-municipal
IWA_LOCAL_FALLBACK_TIMEOUT_SECONDS=180
IWA_LOCAL_FALLBACK_OCR_ENABLED=false
```

The endpoint must be reachable from the worker container. Keep your existing
output-fix source selection when adding a source; fallback sources must use the
evaluated output contracts. Enable OCR only after the image test passes. The
endpoint must end in `/v1/chat/completions`; URL credentials and query parameters
are rejected. Source wildcards are rejected. Timeout accepts 1–600 seconds.

The `local-openai-chat` adapter has its own provider gate, immutable model and
stage configurations, request checkpoints and call receipts. It does not inherit
the remote API key or remote tariff. An unauthenticated server uses a non-secret
placeholder; an authenticated gateway can use `IWA_LOCAL_FALLBACK_API_KEY_FILE`
through a private Compose override that mounts and exposes the file to the worker.
Keep keys out of environment files and command arguments.

To make fallback available to every currently registered source, enumerate the
registry's source IDs in `IWA_LOCAL_FALLBACK_SOURCES` and include the same IDs in
`IWA_OUTPUT_FIX_SOURCES`, preserving any existing output-fix selections. Include
regional sources separately. The list is a configuration snapshot: newly created
sources require an explicit update. This selection preserves source collection,
territorial admission and publication controls; it does not activate disabled
sources. Recreate only the selected environment's worker with its existing image
after validating the resolved Compose configuration and preserving rollback
settings. Verify actual local run results and model provenance for the expanded
scope. The primary still takes preference after recovery, and embedding support
remains separately configured.

A first remote rejection preserves its failed run and schedules the local choice
on a remaining ordinary attempt. It does not extend retry budgets. Pending jobs
outside the source list, and jobs whose local provider is also held, remain
subject to pre-claim deferral. Equivalent copies can use a compatible primary or
local cache while their transports remain blocked. Archive, suspension, territory
and bounded recovery controls continue to apply.

Qwen chat/image support does not supply semantic embeddings. Embedding work keeps
its separately configured provider and gates. Linking can use the local chat
model when its required retrieval inputs are available; a held embedding provider
can still delay new semantic linking. Do not interpret local text/OCR success as
completion of those dependencies or public source acceptance.

[Global and per-source embedding controls](embedding-controls.md) are independent
of the local chat fallback and default to disabled. Both choices are required
for embedding admission and semantic retrieval; ordinary linking remains
available while either is disabled.

## Try two concurrent requests in development

Each worker processes one inference job at a time. When the local server reports
two available slots in `/props`, two replicas can use those slots through the
existing PostgreSQL queue. Before scaling, verify that the resolved development
worker image and environment match the running worker and preserve a database
archive plus private rollback settings. Add the second replica without rebuilding,
recreating the first worker or starting dependencies:

```sh
scripts/compose-env.sh development --profile processing-worker up -d \
  --no-deps --no-recreate --no-build --pull never --scale worker=2 worker
scripts/compose-env.sh development ps --all worker
```

This permits up to two ordinary inference jobs concurrently, including primary
provider jobs after recovery. It is a worker count, not a server-wide limiter for
other clients. Each replica also runs document, acquisition and configured
notification loops; durable queue/source claims and notification locks coordinate
the replicas. Source schedules, admission controls, retries and model settings
retain their existing configuration. No historical replay is requested.

Verify simultaneous processing through `/slots` when the server exposes it, then
inspect overlapping call receipts from distinct queue jobs, returned models,
validated processing results, errors and worker restarts. Keep captures private.
Do not infer a throughput improvement from slot occupancy alone.

Repeat `--scale worker=2` on subsequent worker `up` commands while this trial is
wanted. The repository default remains one replica. To return to one worker:

```sh
scripts/compose-env.sh development --profile processing-worker up -d \
  --no-deps --no-recreate --no-build --pull never --scale worker=1 worker
```

Scaling down stops the excess replica; interrupted inference retains its call
receipt and follows ordinary lease/retry recovery. Originals and histories remain
available.

The initial 2 October 2026 development trial observed both slots occupied in 59 of 61
samples over two minutes. Overlapping HTTP 200 receipts from distinct jobs and
complete stored OCR pages from both workers verified actual parallel processing
with matching returned model provenance. Both workers had zero restarts and the
HTTP/runtime-boundary smoke passed; all pre-existing containers were preserved.
Two replicas were active for that observation. Private samples and receipts retain the
details. Existing admin/configured-image divergence still prevents a full release
image-alignment claim, and this observation does not establish a speedup or source
acceptance.

The operator subsequently requested two additional replicas, bringing the active
development worker count to four with the same image and settings. The two
existing replicas were preserved. At this expansion the server reported one slot;
four worker processes do not establish four simultaneous model executions, and
requests may wait on the server. Use `--scale worker=4` on worker `up` commands to
retain this selection, or `--scale worker=2` to return to the previous trial count.
The scale-down recovery behavior above also applies to that reduction. Continued
observation exposed pre-claim database deadlocks that exhausted recovery and
restarted workers. The corrected worker image serializes bulk queue maintenance
with a database advisory lock, released before claiming jobs or calling models.
All replicas must run this fix; older images do not participate in the lock.
Rollback to an earlier image requires first reducing concurrency to a previously
verified count. The server later reported four slots; server capacity should be
checked again during each trial rather than inferred from the worker count.

After rollout of the tested correction to all four workers, four server slots
were active in 34 of 41 samples over eighty seconds. HTTP 200 receipts and stored
validated classifications from all four workers confirmed actual processing.
Two quotation validation failures remained rejected. No further pre-claim
deadlocks or worker restarts occurred in the observation window, and the HTTP
smoke passed. Four corrected replicas were active for that observation; long-term capacity and
semantic source acceptance require separate observation.

The next operator-requested expansion uses six replicas of the corrected image,
preserving the existing four containers and inference settings. Select
`--scale worker=6` on subsequent worker `up` commands to keep six workers, or
`--scale worker=4` to return to the previously verified count. The same queue
maintenance lock and scale-down recovery apply. Server slot count and processing
availability still require independent observation; starting six workers does
not itself establish six simultaneous model executions.

Verification found six running workers performing queue attempts, with no
restarts or observed pre-claim deadlocks and a passing HTTP/runtime-boundary
smoke. The server initially returned HTTP 503, then exposed six slots. No active
model slots were observed in the first sixty-second sample window, so this
expansion verifies worker activation and queue progress rather than six
simultaneous model calls. Six corrected replicas were active for that observation; detailed runtime
evidence and settings are private.

The 8 October 2026 timeout investigation subsequently reduced development from
six workers to two and then one, using the same image/settings and preserving
the original worker and other services. A verified database archive and private
rollback settings were retained. An isolated recovery OCR call completed in
108 seconds and persisted a complete page with matching returned model; two
simultaneous requests then showed no token progress across repeated samples.
After reduction to one worker, the surviving request resumed generation, but
still reached its original deadline after spending time in the concurrent phase.
A fresh single-worker OCR request then completed in 67.5 seconds and persisted a
complete page with matching model provenance. Compare fresh single-worker calls
separately from that interrupted transition.
A subsequent longer OCR call continued generating but reached the 180-second
deadline with one worker, so worker reduction alone did not eliminate timeouts.
These observations support a capacity investigation, not a confirmed GPU fault,
offloading diagnosis or proof that all timeouts are resolved.

Use `--scale worker=1` on subsequent development worker `up` commands for this
reduced selection. Server context, GPU placement and quantization were not
changed during the worker reduction. Cancelling an in-flight half-open recovery
probe can leave a gate held as `invalid_response` while its call receipt records
`request_cancelled`; investigate both records before diagnosing malformed model
output. Resume only the affected local gate after a healthy bounded server check,
preserving unrelated provider holds and ordinary retry/lease recovery.

## Reviewed Livorno reuse and extended timeout trial — 9 October 2026

The subsequent development repair gives Livorno its independent
`livorno-html-v1` policy for the two exact reviewed CSRF forms. Preflight and
interpretation manifests share this policy; dates, text, links, metadata,
attachments and completeness remain significant. Raw originals and historical
versions retain their original identities. Synthetic boundary tests and isolated
PostgreSQL race checks verify contiguous grouping and zero-call reuse. See
[LIV-011](../territori/09-toscana/comuni/049009-livorno.md).

A verified database archive and previous image/settings were retained before
targeted worker replacement. `IWA_WORKER_IMAGE` selects the candidate only in
development; staging/production still resolve the shared release image. All six
other running containers retained their IDs and start times. HTTP/runtime checks
pass, the remote quota hold remains held, and historical terminal failures are
preserved. Replacement cancelled one ordinary in-flight call; its uncertain
receipt remains subject to ordinary lease recovery.

The selected worker enables Livorno in the existing OCR/interpretation reuse and
preflight lists. Local preparation identified 18 equivalent copies among 36
complete Livorno versions without provider calls. An already queued copy remained
unclaimed with zero attempts while waiting for its representative. Previously
unprepared backlog retains conservative group boundaries; no wholesale historical
relaunch or local historical cache seeding was performed.

This trial keeps one worker and extends the local HTTP timeout from 180 to
600 seconds, the supported upper bound. Context allocation, server slots, model,
quantization and GPU placement were unchanged. Inspect ordinary complete OCR pages
and actual warm-cache associations separately from HTTP success; longer requests
can still fail or delay text jobs sharing the local gate. The initial ordinary
sample persisted three complete Livorno OCR pages; the longest finished in
305 seconds, beyond the former 180-second deadline. No new timeout occurred in
that bounded sample. This verifies the benefit for the observed page, not all
long documents or continuous capacity. This bounded rollout does not complete
the 24-hour quality observation or establish GPU recovery,
source acceptance, remote entitlement recovery or complete backlog processing.

For rollback, restore the private previous development environment and image,
then recreate only one worker with `--no-deps --no-build --pull never`. Keep data
volumes and additive preflight/cache records. Do not restore a database archive
over newly collected evidence as part of an image rollback. Verify runtime,
provider gates and retained histories afterward.

## Deploy and roll back

Run the ordinary Go checks and the processing integration tests on disposable
PostgreSQL. Preserve a verified database dump, the previous image/settings and
private canary evidence. Build the development image and recreate the worker with
the selected image. Use the [acquisition recovery procedure](acquisition-recovery.md)
for a bounded representative canary. Inspect successful run attempts, strict
classification/extraction results, actual returned model, call receipts and
service stability; queue success alone is insufficient. Leave the remote account
hold in place until its entitlement is restored.

To disable routing, set `IWA_LOCAL_FALLBACK_ENABLED=false` and recreate the worker.
For code rollback, restore the prior development image and settings and recreate
the affected application services, retaining data volumes and additive records.
Earlier local runs and remote failed attempts remain available for audit. No
production deployment or public source activation is implied.


Il recupero provider del 4 ottobre completa il task 13.8 e supera il blocco remoto
conservato nelle prove precedenti: sonda autenticata, ripresa controllata, OCR
remoto e pipeline ordinaria riusciti. Il fallback resta configurato e i risultati
locali storici sono conservati. Gli embedding restano disabilitati e non sono
certificati da questa verifica. Vedere [recupero provider](acquisition-recovery.md#verifica-del-recupero-provider--4-ottobre-2026).

## Use a local model as the only primary chat/OCR provider

Set both primary providers in the selected ignored `.local/<environment>.env`:

A primary endpoint may use `http://` only with the `local-openai-chat` adapter
shown here. Every other adapter receives the provider credential and must use
HTTPS: a runtime configured otherwise refuses to start and names the endpoint
setting, without printing its address or the credential. The embedding
endpoint always requires HTTPS.

```dotenv
IWA_QWEN_ADAPTER=local-openai-chat
IWA_QWEN_ENDPOINT=http://local-server:8081/v1/chat/completions
IWA_QWEN_MODEL=qwen3.5-9b
IWA_QWEN_TIMEOUT_SECONDS=600
IWA_QWEN_GATE_SCOPE=local-primary
IWA_OCR_ADAPTER=local-openai-chat
IWA_OCR_ENDPOINT=http://local-server:8081/v1/chat/completions
IWA_OCR_MODEL=qwen3.5-9b
IWA_OCR_TIMEOUT_SECONDS=600
IWA_OCR_GATE_SCOPE=local-primary
IWA_LOCAL_FALLBACK_ENABLED=false
IWA_LOCAL_FALLBACK_OCR_ENABLED=false
```

Use the exact model ID returned by `/v1/models`, rather than assuming the server
still accepts a previous GGUF path. The primary settings apply to all admitted
sources and do not require a remote hold. Classification, extraction, linking
and OCR use the existing local prompts, non-thinking sampling and local accounting.
Primary local configuration requires explicit endpoint/model values, never reads
the shared Regolo key and uses `local-no-key` for an unauthenticated server.
An authenticated gateway requires its own `IWA_QWEN_API_KEY_FILE` and/or
`IWA_OCR_API_KEY_FILE`, mounted privately. Each timeout accepts 1–600 seconds;
remote defaults remain 90 seconds. Compose forwards all primary settings.

Keep evaluated `IWA_OUTPUT_FIX_SOURCES` and existing source/reuse controls.
Disable global embeddings through the [embedding controls](embedding-controls.md)
when only this chat/vision model is permitted; chat/vision capability does not
establish the separate 1024-dimensional embedding contract. With embeddings
disabled and fallback disabled, these primary settings make no Regolo model calls.

Preserve the selected environment's settings, image and database archive, pass
the live synthetic chat/image tests, build the compatible development worker
and recreate only the worker. Verify catalog coexistence, resolved/container
settings, startup and a synthetic request from the worker; inspect fresh durable
call provenance when admitted work becomes available. Existing provider holds,
failed jobs, source admission and completed results remain historical evidence;
a configuration change neither retries terminal jobs nor reinterprets old results.

**11 October 2026 local-primary verification:** ordinary unit tests, vet,
disposable PostgreSQL catalog coexistence/race tests and Compose environment
checks pass. Live synthetic classification, extraction, update linking and OCR
pass on the selected local chat/vision model. The COC extraction fixture accepts
the explicitly stated acronym or full name while retaining activation and
unrelated-time rejection checks. Development adoption replaces only the worker;
resolved/container settings, startup, disabled embedding status, runtime readiness
and a synthetic request from the running worker verify the selected model.
Existing queue deferrals remain preserved; no new ordinary durable provider
receipts were observed in the bounded adoption window. Network addresses,
settings, database archive and response evidence remain private.
