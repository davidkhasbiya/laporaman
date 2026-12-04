
CREATE TABLE IF NOT EXISTS public.reports (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id UUID REFERENCES auth.users (id) ON DELETE SET NULL,
  url TEXT NOT NULL,
  normalized_url TEXT NOT NULL,
  category TEXT NOT NULL CHECK (
    category IN ('online_gambling', 'phishing', 'digital_fraud', 'other')
  ),
  description TEXT,
  status TEXT NOT NULL DEFAULT 'pending_review'
    CHECK (
      status IN (
        'pending_review',
        'under_review',
        'internally_verified',
        'need_more_information',
        'duplicate',
        'completed'
      )
    ),
  tracking_token_hash TEXT UNIQUE,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Indexes
CREATE INDEX IF NOT EXISTS reports_user_id_idx
ON public.reports (user_id);

CREATE INDEX IF NOT EXISTS reports_status_idx
ON public.reports (status);

CREATE INDEX IF NOT EXISTS reports_normalized_url_idx
ON public.reports (normalized_url);

CREATE INDEX IF NOT EXISTS reports_domain_status_idx
ON public.reports (
  lower(
    regexp_replace(
      (regexp_match(
        COALESCE(NULLIF(normalized_url, ''), url),
        '^https?://([^/:?#]+)',
        'i'
      ))[1],
      '\.$',
      ''
    )
  ),
  status
);

-- Row Level Security
ALTER TABLE public.reports ENABLE ROW LEVEL SECURITY;

DROP POLICY IF EXISTS reports_select_own ON public.reports;

CREATE POLICY reports_select_own
ON public.reports
FOR SELECT
TO authenticated
USING ((SELECT auth.uid()) = user_id);

REVOKE ALL ON TABLE public.reports
FROM PUBLIC, anon, authenticated;

GRANT SELECT ON TABLE public.reports TO authenticated;

-- Function for internal website checking
CREATE OR REPLACE FUNCTION public.check_domain_reports(p_domain TEXT)
RETURNS TABLE (
  total_reports BIGINT,
  verified_reports BIGINT,
  unverified_reports BIGINT,
  verified_categories TEXT[],
  unverified_categories TEXT[]
)
LANGUAGE SQL
STABLE
SECURITY DEFINER
SET search_path = ''
AS $$
  WITH matching_reports AS (
    SELECT report.category, report.status
    FROM public.reports AS report
    WHERE NULLIF(trim(p_domain), '') IS NOT NULL
      AND lower(
        regexp_replace(
          (regexp_match(
            COALESCE(NULLIF(report.normalized_url, ''), report.url),
            '^https?://([^/:?#]+)',
            'i'
          ))[1],
          '\.$',
          ''
        )
      ) = lower(trim(p_domain))
  )
  SELECT
    count(*)::BIGINT,
    count(*) FILTER (
      WHERE status = 'internally_verified'
    )::BIGINT,
    count(*) FILTER (
      WHERE status <> 'internally_verified'
    )::BIGINT,
    COALESCE(
      array_agg(DISTINCT category) FILTER (
        WHERE status = 'internally_verified'
      ),
      ARRAY[]::TEXT[]
    ),
    COALESCE(
      array_agg(DISTINCT category) FILTER (
        WHERE status <> 'internally_verified'
      ),
      ARRAY[]::TEXT[]
    )
  FROM matching_reports;
$$;

-- Restrict RPC access to backend service role
REVOKE ALL ON FUNCTION public.check_domain_reports(TEXT)
FROM PUBLIC, anon, authenticated;

GRANT EXECUTE ON FUNCTION public.check_domain_reports(TEXT)
TO service_role;
