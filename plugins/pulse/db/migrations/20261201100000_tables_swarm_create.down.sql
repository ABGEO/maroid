BEGIN;

DROP TABLE swarm_lookups;
DROP TABLE swarm_checkins;
DROP TABLE swarm_venues;
DROP TABLE swarm_connections;
DROP TABLE swarm_categories;
DROP FUNCTION pulse_swarm_lookup_final();
DROP FUNCTION pulse_swarm_connection_fixed();

COMMIT;
