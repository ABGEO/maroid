/// <reference types="leaflet.markercluster" />

// The package types target Leaflet 2. On Leaflet 1.9 its classes take the types of @types/leaflet.markercluster.
declare module 'leaflet.markercluster' {
	import type L from 'leaflet';

	export const MarkerClusterGroup: typeof L.MarkerClusterGroup;
	export type MarkerClusterGroup = L.MarkerClusterGroup;
	export type MarkerCluster = L.MarkerCluster;
}
