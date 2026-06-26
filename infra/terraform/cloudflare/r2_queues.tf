resource "cloudflare_r2_bucket" "audio_cache" {
  account_id = var.cloudflare_account_id
  name       = "raweego-audio-cache"
  location   = "ENAM" # Standard region
}

resource "cloudflare_r2_bucket" "document_storage" {
  account_id = var.cloudflare_account_id
  name       = "raweego-documents"
  location   = "ENAM"
}

# In a true deployment, queues require paid plan and are created via worker scripts or wrangler directly, 
# but they can be bound here if fully provisioned or managed via custom scripts.
# For GitOps, we declare the intent:
# Note: Cloudflare Terraform Provider support for queues might require specific resources like cloudflare_queue
resource "cloudflare_queue" "narration_jobs" {
  account_id = var.cloudflare_account_id
  name       = "raweego-narration-jobs"
}

resource "cloudflare_queue" "llm_jobs" {
  account_id = var.cloudflare_account_id
  name       = "raweego-llm-jobs"
}
