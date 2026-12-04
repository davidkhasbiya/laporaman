CREATE TABLE IF NOT EXISTS public.report_review_history (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  report_id UUID NOT NULL REFERENCES public.reports (id) ON DELETE CASCADE,
  investigator_id UUID NOT NULL REFERENCES public.profiles (id) ON DELETE RESTRICT,
  previous_status TEXT NOT NULL CHECK (
    previous_status IN (
      'pending_review',
      'under_review',
      'internally_verified',
      'need_more_information',
      'duplicate',
      'completed'
    )
  ),
  new_status TEXT NOT NULL CHECK (
    new_status IN (
      'under_review',
      'internally_verified',
      'need_more_information',
      'duplicate',
      'completed'
    )
  ),
  notes TEXT NOT NULL CHECK (char_length(btrim(notes)) BETWEEN 10 AND 2000),
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS report_review_history_report_created_idx
ON public.report_review_history (report_id, created_at DESC, id DESC);

ALTER TABLE public.report_review_history ENABLE ROW LEVEL SECURITY;

REVOKE ALL ON TABLE public.report_review_history
FROM PUBLIC, anon, authenticated;
GRANT SELECT, INSERT ON TABLE public.report_review_history TO service_role;
GRANT SELECT ON TABLE public.reports TO service_role;
GRANT UPDATE (status, updated_at) ON TABLE public.reports TO service_role;

CREATE OR REPLACE FUNCTION public.update_report_review(
  p_report_id UUID,
  p_investigator_id UUID,
  p_expected_status TEXT,
  p_new_status TEXT,
  p_notes TEXT
)
RETURNS TABLE (
  id UUID,
  report_id UUID,
  previous_status TEXT,
  status TEXT,
  notes TEXT,
  created_at TIMESTAMPTZ,
  updated_at TIMESTAMPTZ
)
LANGUAGE plpgsql
SET search_path = ''
AS $$
DECLARE
  review_id UUID;
  review_created_at TIMESTAMPTZ;
  report_updated_at TIMESTAMPTZ;
BEGIN
  IF p_report_id IS NULL
    OR p_investigator_id IS NULL
    OR p_expected_status IS NULL
    OR p_new_status IS NULL
    OR p_new_status NOT IN (
    'under_review',
    'internally_verified',
    'need_more_information',
    'duplicate',
    'completed'
  ) OR p_notes IS NULL OR char_length(btrim(p_notes)) NOT BETWEEN 10 AND 2000 THEN
    RAISE EXCEPTION 'Invalid report review request'
      USING ERRCODE = '22023';
  END IF;

  IF NOT (
    (p_expected_status = 'pending_review' AND p_new_status = 'under_review')
    OR (
      p_expected_status = 'under_review'
      AND p_new_status IN ('internally_verified', 'need_more_information', 'duplicate')
    )
    OR (p_expected_status = 'need_more_information' AND p_new_status = 'under_review')
    OR (p_expected_status = 'internally_verified' AND p_new_status = 'completed')
  ) THEN
    RAISE EXCEPTION 'Invalid report status transition'
      USING ERRCODE = '22023';
  END IF;

  UPDATE public.reports AS report
  SET status = p_new_status,
      updated_at = pg_catalog.now()
  WHERE report.id = p_report_id
    AND report.status = p_expected_status
  RETURNING report.updated_at INTO report_updated_at;

  IF NOT FOUND THEN
    IF EXISTS (SELECT 1 FROM public.reports AS report WHERE report.id = p_report_id) THEN
      RAISE EXCEPTION 'Report status changed concurrently'
        USING ERRCODE = '40001';
    END IF;
    RAISE EXCEPTION 'Report not found'
      USING ERRCODE = 'P0002';
  END IF;

  INSERT INTO public.report_review_history (
    report_id,
    investigator_id,
    previous_status,
    new_status,
    notes
  )
  VALUES (
    p_report_id,
    p_investigator_id,
    p_expected_status,
    p_new_status,
    btrim(p_notes)
  )
  RETURNING report_review_history.id, report_review_history.created_at
  INTO review_id, review_created_at;

  RETURN QUERY
  SELECT
    review_id,
    p_report_id,
    p_expected_status,
    p_new_status,
    btrim(p_notes),
    review_created_at,
    report_updated_at;
END;
$$;

REVOKE ALL ON FUNCTION public.update_report_review(UUID, UUID, TEXT, TEXT, TEXT)
FROM PUBLIC, anon, authenticated;
GRANT EXECUTE ON FUNCTION public.update_report_review(UUID, UUID, TEXT, TEXT, TEXT)
TO service_role;
