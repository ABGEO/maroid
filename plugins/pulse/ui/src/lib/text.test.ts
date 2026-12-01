import assert from 'node:assert/strict';
import { test } from 'node:test';

import type { Flight, HealthValueEvent } from '../api/types.ts';

import {
	eventTitle,
	flightDesignator,
	flightLabels,
	flightTitle,
	healthNumber,
	isHealthEvent,
	sourceLabel,
	swarmTime
} from './text.ts';

// PULSE-SC-129: A Swarm check-in reads in the time zone of the person, and adds the local
// time at the venue when the offsets differ.
test('swarmTime adds the local time at the venue when the offsets differ', () => {
	assert.equal(
		swarmTime({ occurred_at: '2026-11-24T05:00:00Z', offset_minutes: 240 }, 'Asia/Tbilisi'),
		'09:00'
	);
	assert.equal(
		swarmTime({ occurred_at: '2026-11-24T18:00:00Z', offset_minutes: -300 }, 'Asia/Tbilisi'),
		'22:00 (13:00 local)'
	);
});

const flightA: Flight = {
	id: '01a22969-d162-7a55-b03d-ae9ff58d5fe9',
	date: '2026-03-04',
	departure: {
		code: 'TBS',
		name: 'Tbilisi International',
		city: 'Tbilisi',
		latitude: 41.67,
		longitude: 44.95
	},
	arrival: {
		code: 'WAW',
		name: 'Warsaw Chopin',
		city: 'Warsaw',
		latitude: 52.17,
		longitude: 20.97
	},
	airline: { name: 'LOT', iata: 'LO', icao: 'LOT' },
	flight_number: 722,
	aircraft: { code: 'E195', name: 'Embraer 195' },
	distance_km: 2092,
	reason: 'leisure'
};

// PULSE-SC-148: Flight A reads its designator, its title, and its two lines, and a
// flight with the ICAO code alone, or with no number, reads as the scenario gives.
test('a flight reads its designator, its title, and its two lines', () => {
	assert.equal(flightDesignator(flightA), 'LO722');
	assert.equal(flightTitle(flightA), 'TBS → WAW LO722');
	assert.deepEqual(flightLabels(flightA), {
		heading: '4 Mar 2026, TBS Tbilisi → WAW Warsaw',
		details: 'LOT LO722, Embraer 195, 2,092 km, Leisure'
	});

	const icaoAlone: Flight = { ...flightA, airline: { name: 'LOT', icao: 'LOT' } };
	assert.equal(flightDesignator(icaoAlone), 'LOT722');

	const unnumbered: Flight = { ...flightA, flight_number: undefined };
	assert.equal(flightDesignator(unnumbered), undefined);
	assert.equal(flightTitle(unnumbered), 'TBS → WAW');
	assert.equal(flightLabels(unnumbered).details, 'LOT, Embraer 195, 2,092 km, Leisure');
});

const stepsEvent: HealthValueEvent = {
	id: '019ad4a0-0000-7000-8000-000000000001',
	type: 'health_value',
	source: 'apple_health',
	title: 'Steps',
	starts_at: '2026-11-29T20:00:00Z',
	all_day: true,
	date: '2026-11-30',
	health_value: { question_id: '019ad4a0-0000-7000-8000-000000000002', number: 8421 }
};

// PULSE-SC-181: The calendar shows the value of 30 November as "Steps: 8,421" under the
// source "Apple Health".
test('a Health value reads its prompt and its number in the locale', () => {
	const number = (8421).toLocaleString();

	assert.equal(isHealthEvent(stepsEvent), true);
	assert.equal(eventTitle(stepsEvent), `Steps: ${number}`);
	assert.equal(healthNumber(8421, 'steps'), `${number} steps`);
	assert.equal(sourceLabel('apple_health'), 'Apple Health');
});
