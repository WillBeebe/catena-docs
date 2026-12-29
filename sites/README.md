# Sites

Pilot for keeping Catena websites in this repository. The originals remain in
their source repositories and are still the ones to edit until a site is cut over.

| Site | Copied from | Serve from |
| --- | --- | --- |
| `vestigium/` | [`WillBeebe/vestigium`](https://github.com/WillBeebe/vestigium) at `a318fc1` | `sites/vestigium/site` |

Each site is its own Go module. From its folder:

```sh
go run ./cmd/vestigium-site --check
go test ./...
```

To deploy, set the Vercel project's Root Directory to the "Serve from" path.
`vercel.json` there is unchanged from the original.

The browser behaviour test in `site_policy_test.go` needs `gjs` and is skipped
without it.
