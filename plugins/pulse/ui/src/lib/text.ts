import type {
	CalendarEvent,
	ChoiceConfig,
	Condition,
	Flight,
	FlightEvent,
	FlightReason,
	HealthValueEvent,
	NumberConfig,
	Question,
	QuestionType,
	RoundEvent,
	ScaleConfig,
	SwarmCheckin,
	SwarmEvent,
	SwarmOutcome,
	Value
} from '../api';

export const TYPE_LABELS: Record<QuestionType, string> = {
	scale: 'Scale',
	boolean: 'Yes or no',
	number: 'Number',
	choice: 'Choice',
	text: 'Text',
	location: 'Location'
};

const WEEKDAY_LABELS = ['Mon', 'Tue', 'Wed', 'Thu', 'Fri', 'Sat', 'Sun'];

/** The short name of an ISO weekday, 1 for Monday. */
export function weekdayLabel(day: number): string {
	return WEEKDAY_LABELS[day - 1] ?? String(day);
}

/** The weekdays of a check-in as a person reads them. An empty list is every day. */
export function weekdaysText(days: number[]): string {
	if (days.length === 0 || days.length === 7) {
		return 'Every day';
	}

	return [...days]
		.sort((a, b) => a - b)
		.map(weekdayLabel)
		.join(', ');
}

export function scaleOf(question: Question): ScaleConfig | undefined {
	return question.type === 'scale' ? (question.config as ScaleConfig) : undefined;
}

export function numberOf(question: Question): NumberConfig | undefined {
	return question.type === 'number' ? (question.config as NumberConfig) : undefined;
}

export function choicesOf(question: Question): ChoiceConfig['choices'] {
	return question.type === 'choice' ? (question.config as ChoiceConfig).choices : [];
}

// The pages show a point with five decimals, about one metre.
const COORDINATE_DECIMALS = 5;

type Point = Pick<Value, 'latitude' | 'longitude'>;

export function coordinates(value: Point): string {
	return `${value.latitude?.toFixed(COORDINATE_DECIMALS)}, ${value.longitude?.toFixed(COORDINATE_DECIMALS)}`;
}

export function mapLink(value: Point): string {
	const lat = value.latitude?.toFixed(COORDINATE_DECIMALS);
	const lon = value.longitude?.toFixed(COORDINATE_DECIMALS);

	return `https://www.openstreetmap.org/?mlat=${lat}&mlon=${lon}#map=16/${lat}/${lon}`;
}

const CONDITION_LABELS: Record<Condition, string> = {
	clear: 'Clear',
	partly_cloudy: 'Partly cloudy',
	overcast: 'Overcast',
	fog: 'Fog',
	drizzle: 'Drizzle',
	rain: 'Rain',
	snow: 'Snow',
	thunderstorm: 'Thunderstorm'
};

/**
 * The place of a location value as one line: the city, the region, and the country.
 * An empty part, and a region with the name of the city, are left out.
 */
export function placeText(value: Pick<Value, 'place'>): string {
	const place = value.place;

	switch (place?.state) {
		case 'known': {
			const region = place.region === place.city ? undefined : place.region;

			return [place.city, region, place.country].filter(Boolean).join(', ');
		}
		case 'no_place':
			return 'No place';
		case 'unknown':
			return 'Place unknown';
		default:
			return 'Place not yet known';
	}
}

/** The day weather of a location value as one line: `Rain, 12° / 4°, 3.2 mm`. */
export function weatherText(value: Pick<Value, 'weather'>): string {
	const weather = value.weather;

	switch (weather?.state) {
		case 'known': {
			const condition = weather.condition ? CONDITION_LABELS[weather.condition] : '';
			const max = Math.round(weather.temperature_max ?? 0);
			const min = Math.round(weather.temperature_min ?? 0);

			return `${condition}, ${max}° / ${min}°, ${(weather.precipitation ?? 0).toFixed(1)} mm`;
		}
		case 'unknown':
			return 'Weather unknown';
		default:
			return 'Weather not yet known';
	}
}

/** A value as one line of text. A location reads as its coordinates. */
export function valueText(question: Question, value: Value): string {
	switch (question.type) {
		case 'scale':
			return `${value.number} of ${scaleOf(question)?.max}`;
		case 'number': {
			const unit = numberOf(question)?.unit;

			return unit ? `${value.number} ${unit}` : String(value.number);
		}
		case 'boolean':
			return value.boolean ? 'Yes' : 'No';
		case 'choice':
			return choicesOf(question).find((choice) => choice.id === value.choice_id)?.label ?? '';
		case 'text':
			return value.text ?? '';
		case 'location':
			return coordinates(value);
	}
}

/** Whether the event is of a round, so it holds the member round. */
export function isRoundEvent(event: CalendarEvent): event is RoundEvent {
	return event.type === 'round' && 'round' in event;
}

/** Whether the event is of a Swarm check-in, so it holds the member swarm_checkin. */
export function isSwarmEvent(event: CalendarEvent): event is SwarmEvent {
	return event.type === 'swarm_checkin' && 'swarm_checkin' in event;
}

/** Whether the event is of a flight, so it holds the member flight and its date. */
export function isFlightEvent(event: CalendarEvent): event is FlightEvent {
	return event.type === 'flight' && 'flight' in event;
}

/** Whether the event is of a Health value, so it holds the member health_value and its date. */
export function isHealthEvent(event: CalendarEvent): event is HealthValueEvent {
	return event.type === 'health_value' && 'health_value' in event;
}

/** The number of a Health value in the locale, with its unit: "8,421 steps". */
export function healthNumber(number: number, unit?: string): string {
	const text = number.toLocaleString();

	return unit ? `${text} ${unit}` : text;
}

/** A Health value as the calendar reads it: "Steps: 8,421". */
export function healthTitle(prompt: string, number: number, unit?: string): string {
	return `${prompt}: ${healthNumber(number, unit)}`;
}

/** The warning of a metric that stopped: nothing arrived for 48 hours. */
export function staleText(key: string): string {
	return `Apple Health sent nothing for ${key} for 2 days. Check the shortcut and its automation on your iPhone.`;
}

/** The text of an event on the grid: a round reads "Evening, 5 values". */
export function eventTitle(event: CalendarEvent): string {
	if (isHealthEvent(event)) {
		return healthTitle(event.title, event.health_value.number, event.health_value.unit);
	}

	if (!isRoundEvent(event)) {
		return event.title;
	}

	const count = event.round.value_count;

	return `${event.title}, ${count} ${count === 1 ? 'value' : 'values'}`;
}

const SOURCE_LABELS: Record<string, string> = {
	telegram: 'Check-ins',
	swarm: 'Swarm',
	jetlovers: 'Flights',
	apple_health: 'Apple Health'
};

/** The name of a source of values as a person reads it. */
export function sourceLabel(source: string): string {
	return SOURCE_LABELS[source] ?? source;
}

const MINUTE_MS = 60_000;

const clock = (zone: string) =>
	new Intl.DateTimeFormat('en-GB', {
		timeZone: zone,
		hour: '2-digit',
		minute: '2-digit',
		hourCycle: 'h23'
	});

/** The offset of the zone from UTC at the moment, in minutes. */
function offsetOf(moment: Date, zone: string): number {
	const parts = Object.fromEntries(
		new Intl.DateTimeFormat('en-US', {
			timeZone: zone,
			year: 'numeric',
			month: 'numeric',
			day: 'numeric',
			hour: 'numeric',
			minute: 'numeric',
			hourCycle: 'h23'
		})
			.formatToParts(moment)
			.map((part) => [part.type, Number(part.value)])
	);
	const wall = Date.UTC(parts.year, parts.month - 1, parts.day, parts.hour, parts.minute);

	return Math.round((wall - Math.floor(moment.getTime() / MINUTE_MS) * MINUTE_MS) / MINUTE_MS);
}

/**
 * The time of a Swarm check-in in the zone of the person: `22:00`. When the offset at the
 * venue differs, it adds the local time there: `22:00 (13:00 local)`.
 */
export function swarmTime(
	item: Pick<SwarmCheckin, 'occurred_at' | 'offset_minutes'>,
	zone: string
): string {
	const moment = new Date(item.occurred_at);
	const time = clock(zone).format(moment);

	if (offsetOf(moment, zone) === item.offset_minutes) {
		return time;
	}

	const local = clock('UTC').format(new Date(moment.getTime() + item.offset_minutes * MINUTE_MS));

	return `${time} (${local} local)`;
}

const SWARM_OUTCOMES: Record<SwarmOutcome, { text: string; success: boolean }> = {
	connected: {
		text: 'Swarm is connected. Pulse reads your Swarm check-ins every hour.',
		success: true
	},
	refused: { text: 'Swarm was not connected, because you did not allow Maroid.', success: false },
	invalid: { text: 'The connect expired or did not start here. Try again.', success: false },
	account_differs: {
		text: 'That is another Swarm account. Connect the account that you connected first.',
		success: false
	},
	failed: { text: 'Swarm did not answer. Try again later.', success: false }
};

/** The message of the outcome of a connect, or undefined for an unknown code. */
export function swarmOutcome(code: string | null): { text: string; success: boolean } | undefined {
	return code && code in SWARM_OUTCOMES ? SWARM_OUTCOMES[code as SwarmOutcome] : undefined;
}

/** The airline code and the number of a flight: `LO722`, else `LOT722` with the ICAO code alone. */
export function flightDesignator(flight: Flight): string | undefined {
	const prefix = flight.airline?.iata ?? flight.airline?.icao;

	return prefix && flight.flight_number ? `${prefix}${flight.flight_number}` : undefined;
}

/** The title of a flight on the calendar: `TBS → WAW LO722`. */
export function flightTitle(flight: Flight): string {
	const route = `${flight.departure.code} → ${flight.arrival.code}`;
	const designator = flightDesignator(flight);

	return designator ? `${route} ${designator}` : route;
}

const REASON_LABELS: Record<FlightReason, string> = {
	leisure: 'Leisure',
	business: 'Business',
	crew: 'Crew',
	pilot: 'Pilot'
};

// The date of a flight is a calendar day with no zone, so it formats in UTC.
const flightDate = new Intl.DateTimeFormat('en-GB', {
	day: 'numeric',
	month: 'short',
	year: 'numeric',
	timeZone: 'UTC'
});

const kilometres = new Intl.NumberFormat('en-GB');

/**
 * The two lines of a flight: "4 Mar 2026, TBS Tbilisi → WAW Warsaw", and
 * "LOT LO722, Embraer 195, 2,092 km, Leisure". An empty part is left out.
 */
export function flightLabels(flight: Flight): { heading: string; details: string } {
	const airport = (code: string, city?: string, name?: string) => `${code} ${city ?? name}`;
	const date = flightDate.format(new Date(`${flight.date}T00:00:00Z`));
	const airline = [flight.airline?.name, flightDesignator(flight)].filter(Boolean).join(' ');

	return {
		heading: `${date}, ${airport(flight.departure.code, flight.departure.city, flight.departure.name)} → ${airport(flight.arrival.code, flight.arrival.city, flight.arrival.name)}`,
		details: [
			airline,
			flight.aircraft?.name,
			`${kilometres.format(flight.distance_km)} km`,
			flight.reason ? REASON_LABELS[flight.reason] : undefined
		]
			.filter(Boolean)
			.join(', ')
	};
}

const JETLOVERS_PROBLEMS: Record<string, string> = {
	'/problems/dev.maroid.pulse/jetlovers-refused':
		'JetLovers refused the email or the password. Check them and try again.',
	'/problems/dev.maroid.pulse/jetlovers-failed': 'JetLovers did not answer. Try again later.',
	'/problems/dev.maroid.pulse/jetlovers-account-differs':
		'That is another JetLovers account. Connect the account that you connected first.'
};

/** The message of a refused connect of JetLovers, or undefined for another problem type. */
export function jetloversProblem(type: string): string | undefined {
	return JETLOVERS_PROBLEMS[type];
}
