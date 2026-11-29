import L from 'leaflet';
import 'leaflet.markercluster';
import 'leaflet/dist/leaflet.css';
import 'leaflet.markercluster/dist/MarkerCluster.css';

import type { Location, MapSource } from '../api';

const GROUP_RADIUS = 60;
const FRAME_PADDING = 32;
const CITY_ZOOM = 12;
const WORLD_ZOOM = 2;
const WORLD_CENTER: L.LatLngTuple = [20, 0];

/** The map of the location values, behind which Leaflet stays. */
export interface LocationMap {
	/** Puts the locations of the shown sources into the groups, and frames them. */
	fill(locations: Location[], hidden: ReadonlySet<string>): void;
	/** Takes the locations of the hidden sources out of the groups, and puts the others back. */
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
}

/** Builds the map in the element. */
export function createMap(
	element: HTMLElement,
	source: MapSource,
	{ label, onpick }: MapHandlers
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

	// PULSE-DD-064: one group layer for every source, so the values of one point form
	// one group whatever their source.
	const groups = L.markerClusterGroup({
		maxClusterRadius: GROUP_RADIUS,
		spiderfyOnMaxZoom: false,
		showCoverageOnHover: false,
		iconCreateFunction: groupIcon
	}).addTo(map);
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

	function hide(hidden: ReadonlySet<string>): void {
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
		fill(locations, hidden) {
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
			frame(map, shown);
		},
		hide,
		remove() {
			resizing.disconnect();
			map.remove();
		}
	};
}
