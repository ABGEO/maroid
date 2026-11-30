import assert from 'node:assert/strict';
import { test } from 'node:test';

import { greatCircle } from './geo.ts';

const TBS = { latitude: 41.669167, longitude: 44.954722 };
const WAW = { latitude: 52.165833, longitude: 20.967222 };
const NRT = { latitude: 35.76, longitude: 140.39 };
const SFO = { latitude: 37.62, longitude: -122.38 };

const near = (actual: number, expected: number) => Math.abs(actual - expected) < 1e-6;

// PULSE-SC-151: A great circle starts and ends at the airports, bends toward the pole,
// and crosses the 180th meridian as one line.
test('greatCircle answers one line between two airports', () => {
	const line = greatCircle(TBS, WAW, 64);

	assert.equal(line.length, 65);
	assert.ok(near(line[0][0], TBS.latitude) && near(line[0][1], TBS.longitude));
	assert.ok(near(line[64][0], WAW.latitude) && near(line[64][1], WAW.longitude));
	assert.ok(line[32][0] > (TBS.latitude + WAW.latitude) / 2, 'bends north of the straight segment');

	const pacific = greatCircle(NRT, SFO, 64);

	assert.equal(pacific.length, 65);
	assert.ok(near(pacific[0][0], NRT.latitude) && near(pacific[0][1], NRT.longitude));
	assert.ok(near(pacific[64][0], SFO.latitude));
	assert.ok(near(((pacific[64][1] % 360) + 360) % 360, ((SFO.longitude % 360) + 360) % 360));

	for (let i = 1; i < pacific.length; i++) {
		assert.ok(Math.abs(pacific[i][1] - pacific[i - 1][1]) <= 180, `point ${i}`);
	}
});
