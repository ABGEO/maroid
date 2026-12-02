import L from 'leaflet';
import 'leaflet.markercluster';
import 'leaflet/dist/leaflet.css';
import 'leaflet.markercluster/dist/MarkerCluster.css';

import type { Airport, Flight, Location, MapSource } from '../api';
import { greatCircle } from './geo';

/** The source of the flights, which draws in its own layer. */
export const FLIGHT_SOURCE = 'jetlovers';

const GROUP_RADIUS = 60;
const FRAME_PADDING = 32;
const CITY_ZOOM = 12;
const WORLD_ZOOM = 2;
const WORLD_CENTER: L.LatLngTuple = [20, 0];
const LINE_SEGMENTS = 64;

/** The map of the location values, behind which Leaflet stays. */
export interface LocationMap {
	/** Puts the locations of the shown sources into the groups, draws the flights, and frames them. */
	fill(locations: Location[], flights: Flight[], hidden: ReadonlySet<string>): void;
	/** Takes the locations of the hidden sources off the map, and puts the others back. */
	hide(hidden: ReadonlySet<string>): void;
	remove(): void;
}

const LINK_PROTOCOLS = new Set(['http:', 'https:']);

/** The credit of the tile source as HTML. A link that is not on the web reads as text alone. */
function attributionOf(source: MapSource): string {
	const link = document.createElement('a');
	link.textContent = source.attribution;

	if (!URL.canParse(source.url) || !LINK_PROTOCOLS.has(new URL(source.url).protocol)) {
		return link.innerHTML;
	}

	link.href = source.url;
	link.target = '_blank';
	link.rel = 'noopener noreferrer';

	return link.outerHTML;
}

/** Draws a group as a badge with the count of its values. */
export function groupIcon(cluster: L.MarkerCluster): L.DivIcon {
	return L.divIcon({
		html: `<div class="flex size-full items-center justify-center"><span class="badge badge-primary shadow tabular-nums">${cluster.getChildCount()}</span></div>`,
		className: '',
		iconSize: [48, 32]
	});
}

const valueIcon = L.divIcon({
	html: '<div class="flex size-full items-center justify-center"><span class="status status-primary status-xl ring-base-100 ring-2"></span></div>',
	className: '',
	iconSize: [20, 20]
});

const airportIcon = L.divIcon({
	html: '<div class="flex size-full items-center justify-center"><span class="status status-accent status-xl ring-base-100 ring-2"></span></div>',
	className: '',
	iconSize: [20, 20]
});

/** Fits the points with a padding, centers points of one place at the zoom of a city, and shows the world for none. */
export function frame(map: L.Map, points: L.LatLng[]): void {
	if (points.length === 0) {
		map.setView(WORLD_CENTER, WORLD_ZOOM);

		return;
	}

	const bounds = L.latLngBounds(points);
	if (bounds.getNorthEast().equals(bounds.getSouthWest())) {
		map.setView(bounds.getCenter(), Math.min(CITY_ZOOM, map.getMaxZoom()));
	} else {
		map.fitBounds(bounds, { padding: [FRAME_PADDING, FRAME_PADDING] });
	}
}

/** What the page gives the map: the name of a value, and what a press picks. */
export interface MapHandlers {
	label: (location: Location) => string;
	/** A press on a value picks it, and a press on a group at the closest zoom picks its values. */
	onpick: (picked: Location[]) => void;
	/** The name of a flight, which its line carries. */
	flightLabel: (flight: Flight) => string;
	/** A press on a line picks its flight, and a press on an airport picks its flights. */
	onflights: (picked: Flight[]) => void;
}

// Leaflet sets a string tooltip as HTML, so a name reaches it as text alone.
function textOf(value: string): HTMLElement {
	const element = document.createElement('span');
	element.textContent = value;

	return element;
}

/** The flights of each airport code, the latest date first. */
function airportsOf(flights: Flight[]): Map<string, { airport: Airport; flights: Flight[] }> {
	const airports = new Map<string, { airport: Airport; flights: Flight[] }>();

	for (const flight of flights) {
		const ends =
			flight.departure.code === flight.arrival.code
				? [flight.departure]
				: [flight.departure, flight.arrival];

		for (const airport of ends) {
			const entry = airports.get(airport.code) ?? { airport, flights: [] };
			entry.flights.push(flight);
			airports.set(airport.code, entry);
		}
	}

	for (const entry of airports.values()) {
		entry.flights.sort((a, b) => b.date.localeCompare(a.date));
	}

	return airports;
}

/** Builds the map in the element. */
export function createMap(
	element: HTMLElement,
	source: MapSource,
	{ label, onpick, flightLabel, onflights }: MapHandlers
): LocationMap {
	const map = L.map(element, { maxZoom: source.max_zoom }).setView(WORLD_CENTER, WORLD_ZOOM);

	L.tileLayer(source.tile_url, {
		maxZoom: source.max_zoom,
		attribution: attributionOf(source),
		referrerPolicy: 'strict-origin',
		crossOrigin: 'anonymous'
	}).addTo(map);

	const resizing = new ResizeObserver(() => map.invalidateSize());
	resizing.observe(element);

	// One group layer for every source, so the values of one point form one group
	// whatever their source.
	const groups = L.markerClusterGroup({
		maxClusterRadius: GROUP_RADIUS,
		spiderfyOnMaxZoom: false,
		showCoverageOnHover: false,
		iconCreateFunction: groupIcon
	}).addTo(map);
	// The flights draw outside the groups: a line joins two airports, and an airport
	// already joins its flights by its code.
	const flightLayer = L.featureGroup();
	let flightPoints: L.LatLng[] = [];
	const locationOf = new WeakMap<L.Layer, Location>();
	const markersOf = new Map<string, L.Marker[]>();
	const inGroups = new Set<string>();

	groups.on('click', (event: L.LeafletEvent) => {
		const picked = locationOf.get(event.propagatedFrom);
		if (picked) {
			onpick([picked]);
		}
	});
	groups.on('clusterclick', (event: L.LeafletEvent) => {
		if (map.getZoom() < map.getMaxZoom()) {
			return;
		}

		const cluster = event.propagatedFrom as L.MarkerCluster;
		onpick(cluster.getAllChildMarkers().flatMap((marker) => locationOf.get(marker) ?? []));
	});

	function fillFlights(flights: Flight[]): void {
		flightLayer.clearLayers();
		flightPoints = [];

		for (const flight of flights) {
			L.polyline(greatCircle(flight.departure, flight.arrival, LINE_SEGMENTS), {
				className: 'stroke-accent outline-none',
				weight: 3,
				opacity: 1,
				bubblingMouseEvents: false
			})
				.bindTooltip(textOf(flightLabel(flight)), { sticky: true })
				.on('click', () => onflights([flight]))
				.addTo(flightLayer);
		}

		for (const { airport, flights: served } of airportsOf(flights).values()) {
			const point = L.latLng(airport.latitude, airport.longitude);
			flightPoints.push(point);
			L.marker(point, {
				icon: airportIcon,
				title: `${airport.code} ${airport.city ?? airport.name}`
			})
				.on('click', () => onflights(served))
				.addTo(flightLayer);
		}
	}

	function hide(hidden: ReadonlySet<string>): void {
		if (hidden.has(FLIGHT_SOURCE)) {
			flightLayer.remove();
		} else {
			flightLayer.addTo(map);
		}

		for (const [source, markers] of markersOf) {
			if (hidden.has(source) && inGroups.has(source)) {
				groups.removeLayers(markers);
				inGroups.delete(source);
			} else if (!hidden.has(source) && !inGroups.has(source)) {
				groups.addLayers(markers);
				inGroups.add(source);
			}
		}
	}

	return {
		fill(locations, flights, hidden) {
			fillFlights(flights);
			groups.clearLayers();
			markersOf.clear();
			inGroups.clear();

			const shown: L.LatLng[] = [];

			for (const location of locations) {
				const point = L.latLng(location.latitude, location.longitude);
				const marker = L.marker(point, { icon: valueIcon, title: label(location) });
				locationOf.set(marker, location);

				const markers = markersOf.get(location.source) ?? [];
				markers.push(marker);
				markersOf.set(location.source, markers);

				if (!hidden.has(location.source)) {
					shown.push(point);
				}
			}

			hide(hidden);
			frame(map, hidden.has(FLIGHT_SOURCE) ? shown : [...shown, ...flightPoints]);
		},
		hide,
		remove() {
			resizing.disconnect();
			map.remove();
		}
	};
}
