resource "cloudflare_worker_script" "api_gateway" {
  account_id = var.cloudflare_account_id
  name       = "raweego-api-gateway"
  content    = <<EOF
export default {
  async fetch(request, env) {
    // Basic API Gateway Logic:
    // 1. Authenticate JWT (if applicable)
    // 2. Check Cache
    // 3. Rate Limit
    // 4. Forward to Backend
    
    // For local testing/validation, simply pass through
    const url = new URL(request.url);
    const backendUrl = "https://api.raweego.com" + url.pathname + url.search;
    
    return fetch(new Request(backendUrl, request));
  }
}
EOF

  module = true
}

resource "cloudflare_worker_route" "api_gateway_route" {
  zone_id     = var.cloudflare_zone_id
  pattern     = "api.raweego.com/*"
  script_name = cloudflare_worker_script.api_gateway.name
}
