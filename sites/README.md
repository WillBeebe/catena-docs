# Sites

Catena websites served from this repository. Edit each site here: its source
repository no longer deploys it.

| Site | Live at | Copied from | Vercel Root Directory |
| --- | --- | --- | --- |
| `concordia/` | [concordia-bice.vercel.app](https://concordia-bice.vercel.app) | [`WillBeebe/concordia`](https://github.com/WillBeebe/concordia) at `cf87cc1` | `sites/concordia/site` |
| `fabrica/` | [fabrica.fyi](https://fabrica.fyi) | [`WillBeebe/fabrica`](https://github.com/WillBeebe/fabrica) at `e7a6d9a` | `sites/fabrica/site` |
| `speculum/` | [speculum.fyi](https://speculum.fyi) | [`WillBeebe/speculum`](https://github.com/WillBeebe/speculum) at `221f6f2` | `sites/speculum/site` |
| `vestigium/` | [vestigium.fyi](https://vestigium.fyi) | [`WillBeebe/vestigium`](https://github.com/WillBeebe/vestigium) at `a318fc1` | `sites/vestigium/site` |

Each site is its own Go module. From its folder, using the folder's name:

```sh
go run ./cmd/<name>-site --check
go test ./...
```

Pushes to `main` deploy to production.

Where a site has `site_policy_test.go`, its browser behaviour test needs `gjs`
and is skipped without it.
