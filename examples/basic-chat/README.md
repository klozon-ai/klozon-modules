# Module-free public Q&A

Create a disposable site with `klz new example --headless`. Merge the ai section from klozon.ai.yaml into the site's klozon.yaml. The capability name is a site declaration. Enable the selected capability explicitly and configure the model in the server environment.

For an OpenAI-compatible provider set KLZ_LLM_ENDPOINT to the complete HTTPS chat-completions URL, KLZ_LLM_MODEL to its model ID, and KLZ_LLM_API_KEY to the server credential. For a local Ollama service use the complete http://127.0.0.1:11434/api/chat endpoint and the local model name. Configure KLZ_LLM_TIMEOUT if needed. Do not put credentials into the YAML.

Publish a page with the knowledge to answer and run klz serve. No module, workflow, agent runner or additional service is installed by the example.

```sh
curl -X POST http://127.0.0.1:8080/api/v1/ai/chat \
  -H 'Content-Type: application/json' \
  -d '{"message":"question about the published page","lang":"en"}'

curl -N -X POST http://127.0.0.1:8080/api/v1/ai/chat \
  -H 'Content-Type: application/json' -H 'Accept: text/event-stream' \
  -d '{"message":"question about the published page","lang":"en"}'
```

An unmatched question returns clarification and no sources. JSON and SSE report the same source metadata. SSE completes only with a done event. An error or interrupted stream has no done event. The site keeps server-side model and source scope; clients cannot select a site, arbitrary upstream, tools or source types.

For a site previously using the pure answer mode of support/chat, explicitly bind the new capability and change the client to this endpoint. Existing support workflow calls retain their endpoint and identities. Bind ai.context.capability to the former aiSupport capability to preserve existing getAiContext access, or use the newly chosen capability after reviewing the migration.
