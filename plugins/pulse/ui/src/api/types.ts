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
	number?: number;
	boolean?: boolean;
	choice_id?: string;
	text?: string;
	latitude?: number;
	longitude?: number;
	place?: Place;
	weather?: DayWeather;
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

/** The tile source, and the sources of the place, the weather, and the Swarm data, whose licences demand the credit. */
export interface Sources {
	map: MapSource;
	place: Source;
	weather: Source;
	swarm: Source;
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

export type CalendarEvent = RoundEvent | SwarmEvent | EventBase;

export interface EventList {
	items: CalendarEvent[];
	/** Each source with at least one event of the person, at any time. */
	sources: string[];
}
