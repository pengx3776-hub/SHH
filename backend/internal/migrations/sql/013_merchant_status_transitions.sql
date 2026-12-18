BEGIN;
ALTER TABLE merchant_review_events DROP CONSTRAINT merchant_review_events_previous_status_check;
ALTER TABLE merchant_review_events DROP CONSTRAINT merchant_review_events_decision_check;
ALTER TABLE merchant_review_events ADD CONSTRAINT merchant_review_events_transition_check CHECK (
 (previous_status = 'pending' AND decision IN ('approved','rejected'))
 OR (previous_status = 'approved' AND decision = 'suspended')
 OR (previous_status = 'suspended' AND decision = 'approved')
);
COMMIT;
