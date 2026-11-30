/** A point on the globe in degrees. */
export interface GeoPoint {
	latitude: number;
	longitude: number;
}

const RADIANS = Math.PI / 180;

function vector(point: GeoPoint): [number, number, number] {
	const lat = point.latitude * RADIANS;
	const lon = point.longitude * RADIANS;

	return [Math.cos(lat) * Math.cos(lon), Math.cos(lat) * Math.sin(lon), Math.sin(lat)];
}

/**
 * The great circle between two points, as segments + 1 points of [latitude, longitude].
 * Each longitude lies within 180 degrees of the one before it, so a line across the
 * 180th meridian stays one line on the map.
 */
export function greatCircle(from: GeoPoint, to: GeoPoint, segments: number): [number, number][] {
	const a = vector(from);
	const b = vector(to);
	const dot = Math.min(1, Math.max(-1, a[0] * b[0] + a[1] * b[1] + a[2] * b[2]));
	const angle = Math.acos(dot);
	const points: [number, number][] = [];

	for (let i = 0; i <= segments; i++) {
		const share = i / segments;
		// Two points of one place have no circle between them, so the line stays there.
		const [wa, wb] =
			angle < 1e-12
				? [1 - share, share]
				: [
						Math.sin((1 - share) * angle) / Math.sin(angle),
						Math.sin(share * angle) / Math.sin(angle)
					];
		const [x, y, z] = [0, 1, 2].map((k) => wa * a[k] + wb * b[k]);

		const latitude = Math.atan2(z, Math.hypot(x, y)) / RADIANS;
		let longitude = Math.atan2(y, x) / RADIANS;

		const previous = points.at(-1);
		if (previous) {
			longitude += 360 * Math.round((previous[1] - longitude) / 360);
		}

		points.push([latitude, longitude]);
	}

	points[0] = [from.latitude, from.longitude];
	points[segments] = [to.latitude, points[segments][1]];

	return points;
}
