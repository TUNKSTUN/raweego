CREATE EXTENSION IF NOT EXISTS pgcrypto;

CREATE TABLE user_wallets (
    user_id UUID PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    standard_credits BIGINT DEFAULT 0 NOT NULL,
    premium_credits BIGINT DEFAULT 0 NOT NULL,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT timezone('utc'::text, now()) NOT NULL
);

ALTER TABLE settings ADD COLUMN use_premium_narrator BOOLEAN DEFAULT false;
ALTER TABLE settings ADD COLUMN elevenlabs_api_key_encrypted BYTEA;

-- Enable RLS for user_wallets
ALTER TABLE user_wallets ENABLE ROW LEVEL SECURITY;
CREATE POLICY "Users can view own wallet" ON user_wallets FOR SELECT USING (auth.uid() = user_id);

-- Create a trigger to auto-create wallet when user is created
CREATE OR REPLACE FUNCTION public.handle_new_user_wallet() 
RETURNS TRIGGER AS $$
BEGIN
  INSERT INTO public.user_wallets (user_id, standard_credits, premium_credits)
  VALUES (new.id, 10000, 5000); -- Give starter credits
  RETURN new;
END;
$$ LANGUAGE plpgsql SECURITY DEFINER;

CREATE TRIGGER on_auth_user_created_wallet
  AFTER INSERT ON public.users
  FOR EACH ROW EXECUTE PROCEDURE public.handle_new_user_wallet();
