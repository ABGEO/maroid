BEGIN;

DROP TABLE location_lookups;
DROP TABLE day_weathers;
DROP TABLE places;
DROP FUNCTION pulse_lookup_final();
DROP FUNCTION pulse_refuse_update();
DROP INDEX question_values_location_idx;
ALTER TABLE question_values
    DROP CONSTRAINT question_values_user_id_key;

COMMIT;
