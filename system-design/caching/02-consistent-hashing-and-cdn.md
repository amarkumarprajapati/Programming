# Caching — 02: Consistent Hashing & CDN

## Consistent Hashing
When resizing a cache/shard cluster from `N` to `N+1` nodes, naive `hash(key) % N` remaps almost every key.
**Consistent hashing** places both nodes and keys onto a ring (`0` → `2^32 - 1`), so adding/removing a node only remaps ~`K / N` keys.
- **Virtual nodes (vnodes):** assign multiple positions per physical server to keep load balanced even with heterogeneous machines.

## CDN (Content Delivery Network)
- Caches static assets (images, JS/CSS, video) and cacheable API responses at edge PoPs near users.
- **Pull CDN:** edge fetches from origin on first miss and caches according to `Cache-Control` / `ETag`.
- **Push CDN:** you upload static bundles directly to edges.
- **Cache busting:** use content-hashed filenames (`app.a1b2c3.js`) for immutable long TTLs.
