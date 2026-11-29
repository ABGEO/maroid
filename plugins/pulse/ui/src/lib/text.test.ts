import assert from 'node:assert/strict';
import { test } from 'node:test';

import { swarmTime } from './text.ts';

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
