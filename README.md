# cedana-api
Proto store. See [API reference](https://docs.cedana.ai/daemon/references/api).

- `cedana/daemon` and `cedana/plugins`: the daemon's gRPC API, fields in PascalCase.
- `cedana/propagator/v1`: the API a spoke and a gateway serve, `cedana/tokenfactory/v1`: Token Factory's, which the spoke serves beside it, and `cedana/cloud/v1`: Cedana Cloud's. All are served as REST too (protojson), so their fields are snake_case, which JSON shows as lowerCamelCase.
- `cedana-gpu`, `cedana-image-streamer` and `criu`: the GPU controller's, the image streamer's and CRIU's own, each its own module in `buf.yaml`.
