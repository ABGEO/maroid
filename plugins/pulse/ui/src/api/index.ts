import type { ApiClient, Page, PluginHost, RequestOptions } from '@maroid/plugin-sdk';

import type {
	Checkin,
	CheckinPayload,
	Day,
	EventDayPage,
	EventList,
	Flight,
	HealthMetric,
	HealthMetricPayload,
	HealthState,
	JetLoversConnection,
	LocationList,
	Question,
	QuestionPayload,
	Round,
	RoundFilter,
	Settings,
	SettingsPayload,
	Sources,
	SwarmCheckin,
	SwarmConnection,
	Value
} from './types';

export type * from './types';

/** The most days of one page, so a year reads in four pages. */
const DAY_PAGE = '100';

/** A range of local days, both included, as YYYY-MM-DD. */
export interface DayRange {
	from: string;
	to: string;
}

function createSettingsApi(api: ApiClient) {
	return {
		get: () => api.getTagged<Settings>('/settings'),
		put: (payload: SettingsPayload, ifMatch?: string) =>
			api.put<Settings>('/settings', payload, { ifMatch })
	};
}

function createQuestionsApi(api: ApiClient) {
	return {
		list: (archived: boolean, link?: string) =>
			link
				? api.follow<Page<Question>>(link)
				: api.get<Page<Question>>('/questions', { params: { archived: String(archived) } }),
		get: (id: string) => api.getTagged<Question>(`/questions/${id}`),
		create: (payload: QuestionPayload, options?: RequestOptions) =>
			api.post<Question>('/questions', payload, options),
		update: (id: string, payload: QuestionPayload, ifMatch?: string) =>
			api.put<Question>(`/questions/${id}`, payload, { ifMatch }),
		remove: (id: string) => api.del<null>(`/questions/${id}`),
		values: (id: string, range: DayRange, link?: string) =>
			link
				? api.follow<Page<Value>>(link)
				: api.get<Page<Value>>(`/questions/${id}/values`, { params: { ...range } }),
		days: (id: string, range: DayRange, link?: string) =>
			link
				? api.follow<Page<Day>>(link)
				: api.get<Page<Day>>(`/questions/${id}/days`, { params: { ...range, limit: DAY_PAGE } })
	};
}

function createCheckinsApi(api: ApiClient) {
	return {
		list: (link?: string) =>
			link ? api.follow<Page<Checkin>>(link) : api.get<Page<Checkin>>('/checkins'),
		get: (id: string) => api.getTagged<Checkin>(`/checkins/${id}`),
		create: (payload: CheckinPayload, options?: RequestOptions) =>
			api.post<Checkin>('/checkins', payload, options),
		update: (id: string, payload: CheckinPayload, ifMatch?: string) =>
			api.put<Checkin>(`/checkins/${id}`, payload, { ifMatch }),
		remove: (id: string) => api.del<null>(`/checkins/${id}`)
	};
}

function createRoundsApi(api: ApiClient) {
	return {
		list: (filter: RoundFilter, link?: string) =>
			link
				? api.follow<Page<Round>>(link)
				: api.get<Page<Round>>('/rounds', {
						params: Object.fromEntries(
							Object.entries(filter).filter(([, value]) => value !== undefined)
						)
					}),
		get: (id: string) => api.get<Round>(`/rounds/${id}`)
	};
}

function createLocationsApi(api: ApiClient) {
	return {
		list: (range: DayRange | null) =>
			api.get<LocationList>('/locations', range ? { params: { ...range } } : undefined)
	};
}

function createEventsApi(api: ApiClient) {
	return {
		list: (range: DayRange) => api.get<EventList>('/events', { params: { ...range } }),
		days: (range: DayRange, link?: string) =>
			link
				? api.follow<EventDayPage>(link)
				: api.get<EventDayPage>('/event-days', { params: { ...range, limit: DAY_PAGE } })
	};
}

function createSourcesApi(api: ApiClient) {
	return {
		get: () => api.get<Sources>('/sources')
	};
}

function createSwarmApi(api: ApiClient) {
	return {
		connection: () => api.get<SwarmConnection>('/swarm/connection'),
		start: () => api.post<{ url: string }>('/swarm/authorization', {}),
		disconnect: () => api.del<null>('/swarm/connection'),
		checkins: (link?: string) =>
			link
				? api.follow<Page<SwarmCheckin>>(link)
				: api.get<Page<SwarmCheckin>>('/swarm/checkins', { params: { limit: '50' } })
	};
}

function createJetLoversApi(api: ApiClient) {
	return {
		connection: () => api.get<JetLoversConnection>('/jetlovers/connection'),
		connect: (email: string, password: string) =>
			api.put<JetLoversConnection>('/jetlovers/connection', { email, password }),
		disconnect: () => api.del<null>('/jetlovers/connection'),
		flights: (link?: string) =>
			link
				? api.follow<Page<Flight>>(link)
				: api.get<Page<Flight>>('/jetlovers/flights', { params: { limit: '50' } })
	};
}

function createHealthApi(api: ApiClient) {
	return {
		get: () => api.get<HealthState>('/health'),
		getMetric: (id: string) => api.getTagged<HealthMetric>(`/health/metrics/${id}`),
		create: (payload: HealthMetricPayload, options?: RequestOptions) =>
			api.post<HealthMetric>('/health/metrics', payload, options),
		update: (id: string, payload: HealthMetricPayload, ifMatch?: string) =>
			api.put<HealthMetric>(`/health/metrics/${id}`, payload, { ifMatch }),
		remove: (id: string) => api.del<null>(`/health/metrics/${id}`)
	};
}

export function createPulseApi(host: PluginHost) {
	return {
		settings: createSettingsApi(host.api),
		questions: createQuestionsApi(host.api),
		checkins: createCheckinsApi(host.api),
		rounds: createRoundsApi(host.api),
		sources: createSourcesApi(host.api),
		locations: createLocationsApi(host.api),
		events: createEventsApi(host.api),
		swarm: createSwarmApi(host.api),
		jetlovers: createJetLoversApi(host.api),
		health: createHealthApi(host.api)
	};
}

export type PulseApi = ReturnType<typeof createPulseApi>;
