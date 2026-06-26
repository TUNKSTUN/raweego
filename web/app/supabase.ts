import { createClient } from '@supabase/supabase-js';
import { environment } from '../environments/env_dev';

export const supabase = createClient(environment.supabaseUrl, environment.supabaseAnonKey);
