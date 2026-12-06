import type { Page } from '@maroid/plugin-sdk';

export type QuestionType = 'scale' | 'boolean' | 'number' | 'choice' | 'text' | 'location';

export interface Settings {
	enabled: boolean;
	paused_until: string | null;
	updated_at: string;
}

export interface SettingsPayload {
	enabled: boolean;
	paused_until: string | null;
}

export interface ScaleConfig {
	min: number;
	max: number;
	low_label?: string;
	high_label?: string;
}

export interface NumberConfig {
	min: number;
	max: number;
	unit?: string;
	quick_values?: number[];
}

export interface Choice {
	/** Absent on a choice that a write adds. */
	id?: string;
	label: string;
}

export interface ChoiceConfig {
	choices: Choice[];
}

export type QuestionConfig = ScaleConfig | NumberConfig | ChoiceConfig;

export interface Value {
	id: string;
	occurred_at: string;
	answered_at: string;
	source: string;
	/** The day of a Health value, with no zone. Present for the source apple_health alone. */
	date?: string;
	number?: number;
	boolean?: boolean;
	choice_id?: string;
	text?: string;
	latitude?: number;
	longitude?: number;
	place?: Place;
	weather?: DayWeather;
	/** The round that recorded the value. GET /questions/{id}/values alone answers it. */
	round_id?: string;
}

/** The place of a location value. The names are set when the state is known. */
export interface Place {
	state: 'not_yet' | 'known' | 'no_place' | 'unknown';
	city?: string;
	region?: string;
	country?: string;
	country_code?: string;
}

export type Condition =
	'clear' | 'partly_cloudy' | 'overcast' | 'fog' | 'drizzle' | 'rain' | 'snow' | 'thunderstorm';

/** The weather of the local day of a location value, in °C, mm, cm, hours, and km/h. */
export interface DayWeather {
	state: 'not_yet' | 'known' | 'unknown';
	date?: string;
	condition?: Condition;
	temperature_max?: number;
	temperature_min?: number;
	temperature_mean?: number;
	precipitation?: number;
	snowfall?: number;
	sunshine?: number;
	wind_speed_max?: number;
}

export interface Source {
	attribution: string;
	url: string;
}

/** The tile source of the map: its attribution, the address of a tile, and its closest zoom. */
export interface MapSource extends Source {
	tile_url: string;
	max_zoom: number;
}

/** The tile source, and the sources of the place, the weather, the Swarm data, and the flights, whose licences demand the credit. */
export interface Sources {
	map: MapSource;
	place: Source;
	weather: Source;
	swarm: Source;
	jetlovers: Source;
	apple_health: Source;
}

/** The connection of the person to JetLovers. Pulse keeps the token alone, never the password. */
export interface JetLoversConnection {
	state: 'not_connected' | 'connected' | 'needs_reconnect';
	synced_at?: string;
	failed_at?: string;
	failure?: string;
}

/** An airport of a flight. */
export interface Airport {
	code: string;
	name: string;
	city?: string;
	country?: string;
	country_code?: string;
	latitude: number;
	longitude: number;
}

export type FlightClass =
	'economy' | 'premium_economy' | 'business' | 'first' | 'private_jet' | 'pilot' | 'crew';

export type FlightReason = 'leisure' | 'business' | 'crew' | 'pilot';

export type SeatType = 'window' | 'middle' | 'aisle' | 'pilot' | 'jumpseat';

/** A flight: a calendar date with no zone, its airports, and the distance in kilometres. */
export interface Flight {
	id: string;
	date: string;
	departure: Airport;
	arrival: Airport;
	airline?: { name: string; iata?: string; icao?: string };
	flight_number?: number;
	aircraft?: { code: string; name: string };
	registration?: string;
	seat?: string;
	distance_km: number;
	class?: FlightClass;
	reason?: FlightReason;
	seat_type?: SeatType;
}

/** The values, the Swarm check-ins, and the flights of a range. */
export interface LocationList {
	items: Location[];
	flights: Flight[];
}

/** The connection of the person to Swarm. Available is false when the installation holds no credentials of Swarm. */
export interface SwarmConnection {
	available: boolean;
	state: 'not_connected' | 'connected' | 'needs_reconnect';
	synced_at?: string;
	failed_at?: string;
	failure?: string;
}

/** A Swarm check-in: the moment in UTC, the offset at the venue in minutes, and the venue. */
export interface SwarmCheckin {
	id: string;
	occurred_at: string;
	offset_minutes: number;
	shout?: string;
	venue: { name: string; category?: string; latitude: number; longitude: number };
	place?: Place;
	weather?: DayWeather;
}

/** The outcome of a connect, in the query swarm of the return to Preferences. */
export type SwarmOutcome = 'connected' | 'refused' | 'invalid' | 'account_differs' | 'failed';

/** A location value of a range, with the round that recorded it. */
export interface Location {
	id: string;
	occurred_at: string;
	source: string;
	latitude: number;
	longitude: number;
	place?: Place;
	weather?: DayWeather;
	/** Present on a value of a round. */
	round_id?: string;
	checkin_name?: string;
	/** Present when the source is swarm. */
	swarm_checkin?: SwarmCheckin;
}

export interface Question {
	id: string;
	type: QuestionType;
	prompt: string;
	archived: boolean;
	/** Present on a scale, a number, and a choice. */
	config?: QuestionConfig;
	value_count: number;
	latest?: Value;
	created_at: string;
	updated_at: string;
}

export interface QuestionPayload {
	type: QuestionType;
	prompt: string;
	archived: boolean;
	config?: QuestionConfig;
}

export interface Checkin {
	id: string;
	name: string;
	/** HH:MM, local to the zone of the schedule. */
	local_times: string[];
	/** ISO weekdays, 1 for Monday. An empty list is every day. */
	weekdays: number[];
	enabled: boolean;
	question_ids: string[];
	created_at: string;
	updated_at: string;
}

export interface CheckinPayload {
	name: string;
	local_times: string[];
	weekdays: number[];
	enabled: boolean;
	question_ids: string[];
}

export interface Day {
	/** YYYY-MM-DD, local to the zone of the schedule. */
	date: string;
	count: number;
	mean?: number;
	min?: number;
	max?: number;
	yes_count?: number;
	/** The choice with the most values of the day. A tie goes to the first choice. */
	choice_id?: string;
}

/** The count of events of each source on one local day. */
export interface EventDay {
	date: string;
	/** Keyed by source: telegram, swarm, jetlovers, apple_health. */
	counts: Record<string, number>;
}

export interface EventDayPage extends Page<EventDay> {
	/** The first day with an event of the person, absent when none. */
	first_date?: string;
	sources: string[];
}

export type RoundState = 'offered' | 'started' | 'done' | 'declined' | 'expired';

export type RoundQuestionState = 'pending' | 'waiting' | 'answered' | 'skipped' | 'expired';

export interface RoundQuestion {
	/** Names a question of the questions list, active or archived. */
	question_id: string;
	state: RoundQuestionState;
	value?: Value;
}

export interface Round {
	id: string;
	/** Absent when the check-in was deleted. */
	checkin_id?: string;
	/** The name of the check-in when the round fired. */
	checkin_name: string;
	occurrence_at: string;
	state: RoundState;
	questions: RoundQuestion[];
}

export interface RoundFilter {
	checkin_id?: string;
	state?: RoundState;
}

/** The members of every event of the calendar, whatever its type. */
export interface EventBase {
	id: string;
	/** Names the member that holds the members of the type. A later importer adds a type. */
	type: string;
	source: string;
	starts_at: string;
	title: string;
	/** Present and true for an event with a day and no hour. */
	all_day?: boolean;
	/** The day of an all-day event, with no zone. */
	date?: string;
}

/** An event of a round that holds at least one value. */
export interface RoundEvent extends EventBase {
	type: 'round';
	round: { id: string; value_count: number };
}

/** An event of a Swarm check-in, titled with its venue. */
export interface SwarmEvent extends EventBase {
	type: 'swarm_checkin';
	swarm_checkin: SwarmCheckin;
}

/** An all-day event of a flight, titled with its airports and its designator. */
export interface FlightEvent extends EventBase {
	type: 'flight';
	all_day: true;
	date: string;
	flight: Flight;
}

/** An all-day event of a Health value, titled with the prompt of its question. */
export interface HealthValueEvent extends EventBase {
	type: 'health_value';
	all_day: true;
	date: string;
	health_value: { question_id: string; number: number; unit?: string };
}

export type CalendarEvent = RoundEvent | SwarmEvent | FlightEvent | HealthValueEvent | EventBase;

export interface EventList {
	items: CalendarEvent[];
	/** Each source with at least one event of the person, at any time. */
	sources: string[];
}

/** One Apple Health metric of the person, its question, and its last receipt. */
export interface HealthMetric {
	id: string;
	/** The name of the metric in a push. */
	key: string;
	question: { id: string; prompt: string; archived: boolean };
	/** The moment the question was set. */
	linked_at: string;
	received_at?: string;
	/** True when nothing arrived for 48 hours after the later of linked_at and received_at. */
	stale: boolean;
	created_at: string;
	updated_at: string;
}

/** The body of a create or a change of a metric. */
export interface HealthMetricPayload {
	key: string;
	question_id: string;
}

/** The address of a push, and every metric that pulse accepts. */
export interface HealthState {
	push_url: string;
	metrics: HealthMetric[];
}
