# cedana-api
Proto store. See [API reference](https://docs.cedana.ai/daemon/references/api).

- `cedana/daemon` and `cedana/plugins`: the daemon's gRPC API, fields in PascalCase.
- `cedana/propagator/v1`: the API a spoke and a gateway serve, and `cedana/cloud/v1`: Cedana Cloud's. Both are served as REST too (protojson), so their fields are snake_case, which JSON shows as lowerCamelCase.
