import { defineRoute } from '@maroid/plugin-sdk';

export const routes = {
	'/data': defineRoute(() => import('./pages/data/Data.svelte')),
	'/data/:question': defineRoute(() => import('./pages/data/Data.svelte')),
	'/history': defineRoute(() => import('./pages/history/History.svelte')),
	'/history/:checkin': defineRoute(() => import('./pages/history/History.svelte')),
	'/map': defineRoute(() => import('./pages/map/Map.svelte')),
	'/history/rounds/:round': defineRoute(() => import('./pages/round/Round.svelte')),
	'/calendar': defineRoute(() => import('./pages/calendar/Calendar.svelte')),
	'/calendar/:view/:date': defineRoute(() => import('./pages/calendar/Calendar.svelte')),
	'/checkins': defineRoute(() => import('./pages/checkins/Checkins.svelte')),
	'/questions': defineRoute(() => import('./pages/questions/Questions.svelte')),
	'/health': defineRoute(() => import('./pages/health/Health.svelte')),
	'/preferences': defineRoute(() => import('./pages/settings/Settings.svelte')),
	'/swarm': defineRoute(() => import('./pages/swarm/Swarm.svelte')),
	'/flights': defineRoute(() => import('./pages/flights/Flights.svelte'))
};
