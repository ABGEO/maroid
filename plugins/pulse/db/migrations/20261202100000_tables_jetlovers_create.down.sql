BEGIN;

DROP TABLE jetlovers_flights;
DROP TABLE jetlovers_airports;
DROP TABLE jetlovers_connections;
DROP TABLE jetlovers_aircraft;
DROP TABLE jetlovers_airlines;
DROP FUNCTION pulse_jetlovers_connection_fixed();

COMMIT;
