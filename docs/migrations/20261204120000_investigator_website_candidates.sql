CREATE OR REPLACE FUNCTION public.investigator_candidate_summary(
  p_query TEXT DEFAULT NULL,
  p_status TEXT DEFAULT NULL,
  p_category TEXT DEFAULT NULL,
  p_domain TEXT DEFAULT NULL
)
RETURNS TABLE (
  domain TEXT,
  report_count BIGINT,
  verified_report_count BIGINT,
  unverified_report_count BIGINT,
  categories JSONB,
  status_counts JSONB,
  latest_report_at TIMESTAMPTZ
)
LANGUAGE SQL
STABLE
SET search_path = ''
AS $$
  WITH report_domains AS (
    SELECT
      report.category,
      report.status,
      report.created_at,
      lower(
        regexp_replace(
          (regexp_match(
            COALESCE(NULLIF(report.normalized_url, ''), report.url),
            '^https?://([^/:?#]+)',
            'i'
          ))[1],
          '\.$',
          ''
        )
      ) AS domain
    FROM public.reports AS report
  ),
  filtered_reports AS (
    SELECT report_domains.*
    FROM report_domains
    WHERE report_domains.domain IS NOT NULL
      AND report_domains.domain <> ''
      AND (
        NULLIF(trim(p_query), '') IS NULL
        OR position(lower(trim(p_query)) IN report_domains.domain) > 0
      )
      AND (p_status IS NULL OR report_domains.status = p_status)
      AND (p_category IS NULL OR report_domains.category = p_category)
      AND (p_domain IS NULL OR report_domains.domain = lower(trim(p_domain)))
  ),
  candidate_counts AS (
    SELECT
      domain,
      count(*) AS report_count,
      count(*) FILTER (WHERE status = 'internally_verified') AS verified_report_count,
      count(*) FILTER (WHERE status <> 'internally_verified') AS unverified_report_count,
      max(created_at) AS latest_report_at
    FROM filtered_reports
    GROUP BY domain
  ),
  category_counts AS (
    SELECT
      domain,
      jsonb_agg(
        jsonb_build_object('category', category, 'count', category_count)
        ORDER BY category
      ) AS categories
    FROM (
      SELECT domain, category, count(*) AS category_count
      FROM filtered_reports
      GROUP BY domain, category
    ) AS grouped_categories
    GROUP BY domain
  ),
  status_counts AS (
    SELECT
      domain,
      jsonb_agg(
        jsonb_build_object('status', status, 'count', status_count)
        ORDER BY status
      ) AS status_counts
    FROM (
      SELECT domain, status, count(*) AS status_count
      FROM filtered_reports
      GROUP BY domain, status
    ) AS grouped_statuses
    GROUP BY domain
  )
  SELECT
    candidate_counts.domain,
    candidate_counts.report_count,
    candidate_counts.verified_report_count,
    candidate_counts.unverified_report_count,
    category_counts.categories,
    status_counts.status_counts,
    candidate_counts.latest_report_at
  FROM candidate_counts
  JOIN category_counts USING (domain)
  JOIN status_counts USING (domain);
$$;

CREATE OR REPLACE FUNCTION public.list_investigator_candidates(
  p_query TEXT DEFAULT NULL,
  p_status TEXT DEFAULT NULL,
  p_category TEXT DEFAULT NULL,
  p_page INTEGER DEFAULT 1,
  p_limit INTEGER DEFAULT 20
)
RETURNS JSONB
LANGUAGE plpgsql
STABLE
SET search_path = ''
AS $$
DECLARE
  response JSONB;
BEGIN
  IF p_page IS NULL OR p_page < 1 OR p_limit IS NULL OR p_limit < 1 OR p_limit > 100 THEN
    RAISE EXCEPTION 'Invalid candidate pagination'
      USING ERRCODE = '22023';
  END IF;

  WITH candidates AS (
    SELECT *
    FROM public.investigator_candidate_summary(p_query, p_status, p_category, NULL)
  ),
  page_items AS (
    SELECT *
    FROM candidates
    ORDER BY latest_report_at DESC, domain ASC
    LIMIT p_limit
    OFFSET ((p_page::BIGINT - 1) * p_limit)
  ),
  candidate_total AS (
    SELECT count(*) AS total
    FROM candidates
  )
  SELECT jsonb_build_object(
    'items',
    COALESCE(
      (
        SELECT jsonb_agg(to_jsonb(page_items) ORDER BY page_items.latest_report_at DESC, page_items.domain ASC)
        FROM page_items
      ),
      '[]'::JSONB
    ),
    'pagination',
    jsonb_build_object(
      'page', p_page,
      'limit', p_limit,
      'total', candidate_total.total,
      'total_pages',
        CASE
          WHEN candidate_total.total = 0 THEN 0
          ELSE ((candidate_total.total + p_limit - 1) / p_limit)
        END
    )
  )
  INTO response
  FROM candidate_total;

  RETURN response;
END;
$$;

CREATE OR REPLACE FUNCTION public.get_investigator_candidate(
  p_domain TEXT
)
RETURNS JSONB
LANGUAGE SQL
STABLE
SET search_path = ''
AS $$
  WITH candidate AS (
    SELECT *
    FROM public.investigator_candidate_summary(NULL, NULL, NULL, p_domain)
  ),
  report_domains AS (
    SELECT
      report.id,
      report.url,
      report.category,
      report.status,
      report.created_at,
      lower(
        regexp_replace(
          (regexp_match(
            COALESCE(NULLIF(report.normalized_url, ''), report.url),
            '^https?://([^/:?#]+)',
            'i'
          ))[1],
          '\.$',
          ''
        )
      ) AS domain
    FROM public.reports AS report
  ),
  related_reports AS (
    SELECT id, url, category, status, created_at
    FROM report_domains
    WHERE domain = lower(trim(p_domain))
    ORDER BY created_at DESC, id DESC
    LIMIT 101
  )
  SELECT COALESCE(
    (
      SELECT jsonb_build_object(
        'domain', candidate.domain,
        'report_count', candidate.report_count,
        'verified_report_count', candidate.verified_report_count,
        'unverified_report_count', candidate.unverified_report_count,
        'categories', candidate.categories,
        'status_counts', candidate.status_counts,
        'latest_report_at', candidate.latest_report_at,
        'reports',
          COALESCE(
            (
              SELECT jsonb_agg(
                jsonb_build_object(
                  'id', related_reports.id,
                  'url', related_reports.url,
                  'category', related_reports.category,
                  'status', related_reports.status,
                  'created_at', related_reports.created_at
                )
                ORDER BY related_reports.created_at DESC, related_reports.id DESC
              )
              FROM (
                SELECT *
                FROM related_reports
                ORDER BY created_at DESC, id DESC
                LIMIT 100
              ) AS related_reports
            ),
            '[]'::JSONB
          ),
        'reports_truncated', (SELECT count(*) > 100 FROM related_reports)
      )
      FROM candidate
    ),
    'null'::JSONB
  );
$$;

REVOKE ALL ON FUNCTION public.investigator_candidate_summary(TEXT, TEXT, TEXT, TEXT)
FROM PUBLIC, anon, authenticated;
REVOKE ALL ON FUNCTION public.list_investigator_candidates(TEXT, TEXT, TEXT, INTEGER, INTEGER)
FROM PUBLIC, anon, authenticated;
REVOKE ALL ON FUNCTION public.get_investigator_candidate(TEXT)
FROM PUBLIC, anon, authenticated;

GRANT EXECUTE ON FUNCTION public.investigator_candidate_summary(TEXT, TEXT, TEXT, TEXT)
TO service_role;
GRANT EXECUTE ON FUNCTION public.list_investigator_candidates(TEXT, TEXT, TEXT, INTEGER, INTEGER)
TO service_role;
GRANT EXECUTE ON FUNCTION public.get_investigator_candidate(TEXT)
TO service_role;
