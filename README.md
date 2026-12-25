# cedana-api
Proto store. See [API reference](https://docs.cedana.ai/daemon/references/api).

- `cedana/daemon` and `cedana/plugins`: the daemon's gRPC API, fields in PascalCase.
- `cedana/propagator/v1`: the API a spoke and a gateway serve, `cedana/tokenfactory/v1`: Token Factory's, which the spoke serves beside it, and `cedana/cloud/v1`: Cedana Cloud's. All are served as REST too (protojson), so their fields are snake_case, which JSON shows as lowerCamelCase.
- `cedana-gpu`, `cedana-image-streamer` and `criu`: the GPU controller's, the image streamer's and CRIU's own, each its own module in `buf.yaml`.

## API docs

`apidocs` is a Go module that serves the REST APIs as web pages: OpenAPI made from the protos, shown with [Scalar](https://github.com/scalar/scalar) (MIT, embedded, so the page works with no internet). The spoke, the gateway and Cedana Cloud each serve theirs at `/v1/docs`, with the OpenAPI at `/v1/docs/openapi.json`; reading them takes no sign-in.

A comment above an `rpc` is what the page says of it: its first sentence is the title. A comment above a field, or after it on its line, describes the field. After changing a proto, make the pages again (it needs [buf](https://buf.build/docs/cli)) and commit them:

```sh
cd apidocs && go generate ./...
```

To move to a newer Scalar, replace `scalar.js.gz` with `dist/browser/standalone.js` of the npm package `@scalar/api-reference`, compressed with `gzip -9n` (now 1.89.0).
