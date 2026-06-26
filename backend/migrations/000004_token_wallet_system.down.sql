DROP TRIGGER IF EXISTS on_auth_user_created_wallet ON public.users;
DROP FUNCTION IF EXISTS public.handle_new_user_wallet();

ALTER TABLE settings DROP COLUMN IF EXISTS use_premium_narrator;
ALTER TABLE settings DROP COLUMN IF EXISTS elevenlabs_api_key_encrypted;

DROP TABLE IF EXISTS user_wallets;
