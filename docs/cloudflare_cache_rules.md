# Cloudflare CDN Cache Rules for RaweeGo

To optimize delivery of your audio chunks (preventing massive egress fees from R2), you must configure Cloudflare Cache Rules.

## 1. The Strategy
We want to cache `.opus` audio files globally and immutably at the Cloudflare Edge. Since `chunk_001.opus` for a specific document never changes after generation, we can cache it permanently.

## 2. Configuration via Dashboard

1. Navigate to **Cloudflare Dashboard** -> Your Domain.
2. Go to **Caching** -> **Cache Rules**.
3. Click **Create rule**.

### Rule Name
`Cache Audio OPUS Chunks`

### When incoming requests match...
- Select **Custom rule**
- **Field:** `URI Path`
- **Operator:** `contains`
- **Value:** `.opus`

*(Alternatively, you can scope it to exactly your R2 path: `URI Path starts with /narrations/`)*

### Then... (Cache eligibility)
- Select **Eligible for cache**

### Edge TTL
- Select **Ignore cache-control header and use this TTL**
- **Duration:** `1 month` (or `1 year`)

### Browser TTL
- Select **Ignore cache-control header and use this TTL**
- **Duration:** `1 month`

## 3. Terraform Equivalent (If using IaC)

```hcl
resource "cloudflare_ruleset" "cache_opus_audio" {
  zone_id     = var.cloudflare_zone_id
  name        = "Cache Audio OPUS Chunks"
  description = "Aggressively cache audio chunks at the edge"
  kind        = "zone"
  phase       = "http_request_cache_settings"

  rules {
    action = "set_cache_settings"
    expression = "(http.request.uri.path contains \".opus\")"
    description = "Cache Opus Audio"
    action_parameters {
      cache = true
      edge_ttl {
        mode = "override_origin"
        default = 2592000 # 1 month
      }
      browser_ttl {
        mode = "override_origin"
        default = 2592000 # 1 month
      }
    }
  }
}
```

## 4. Verification
After applying, load an audio chunk via your React Native app. 
Inspect the response headers using `curl -I https://<your-domain>/narrations/.../chunk_001.opus`:
- First request: `cf-cache-status: MISS`
- Second request: `cf-cache-status: HIT`
