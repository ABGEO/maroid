import type { RouteParams } from '@maroid/plugin-sdk';
import { Calendar, type EventInput } from 'fullcalendar';
import dayGridPlugin from 'fullcalendar/daygrid';
import 'fullcalendar/skeleton.css';
import classicTheme from 'fullcalendar/themes/classic';
import 'fullcalendar/themes/classic/theme.css';
import timeGridPlugin from 'fullcalendar/timegrid';

import { addDays, addMonths, mondayOf } from './days';

export type CalendarView = 'month' | 'week' | 'day';

export const VIEWS: CalendarView[] = ['month', 'week', 'day'];

const VIEW_TYPES: Record<CalendarView, string> = {
	month: 'dayGridMonth',
	week: 'timeGridWeek',
	day: 'timeGridDay'
};

const DAY_EVENTS_MAX = 3;
const MONDAY = 1;
// A point event needs a height in the hour grid. Half an hour keeps two check-ins an
// hour apart from touching.
const POINT_HEIGHT = '00:30';
const DATE_PATTERN = /^\d{4}-\d{2}-\d{2}$/;

/** The view and the first day of the period that the address of the calendar holds. */
export interface Period {
	view: CalendarView;
	date: string;
}

function isDate(value: string | undefined): value is string {
	if (value === undefined || !DATE_PATTERN.test(value)) {
		return false;
	}

	const moment = Date.parse(`${value}T00:00:00Z`);

	return !Number.isNaN(moment) && new Date(moment).toISOString().startsWith(value);
}

/** The first day of the period of the view that holds the date. */
export function firstOf(view: CalendarView, date: string): string {
	switch (view) {
		case 'month':
			return `${date.slice(0, 8)}01`;
		case 'week':
			return mondayOf(date);
		case 'day':
			return date;
	}
}

/** The period of the route, or the week of today for an address that names none. */
export function readAddress(params: RouteParams, today: string): Period {
	const view = VIEWS.find((known) => known === params.view);

	if (view === undefined || !isDate(params.date)) {
		return { view: 'week', date: firstOf('week', today) };
	}

	return { view, date: firstOf(view, params.date) };
}

/** The plugin path of a period. */
export function addressOf(period: Period): string {
	return `/calendar/${period.view}/${firstOf(period.view, period.date)}`;
}

/** The periods before and after a period of the same view. */
export function periodLinks(period: Period): { previous: Period; next: Period } {
	const first = firstOf(period.view, period.date);
	const step = (count: number): string => {
		switch (period.view) {
			case 'month':
				return addMonths(first, count);
			case 'week':
				return addDays(first, 7 * count);
			case 'day':
				return addDays(first, count);
		}
	};

	return {
		previous: { view: period.view, date: step(-1) },
		next: { view: period.view, date: step(1) }
	};
}

export interface CalendarSetup {
	period: Period;
	timeZone: string;
	/** The first and the last day of the grid, both included, and the title of the period. */
	onrange(from: string, to: string, title: string): void;
	onday(date: string): void;
	onpick(id: string): void;
}

/** The grid of the calendar, behind which FullCalendar stays. */
export interface EventCalendar {
	/**
	 * Shows the events in the order of the answer, which each event carries as its
	 * `position`, and the all-day row of the hour grid only when one is all-day.
	 */
	show(events: EventInput[]): void;
	remove(): void;
}

export function createCalendar(element: HTMLElement, setup: CalendarSetup): EventCalendar {
	const calendar: Calendar = new Calendar(element, {
		plugins: [dayGridPlugin, timeGridPlugin, classicTheme],
		initialView: VIEW_TYPES[setup.period.view],
		initialDate: setup.period.date,
		timeZone: setup.timeZone,
		headerToolbar: false,
		firstDay: MONDAY,
		dayMaxEvents: DAY_EVENTS_MAX,
		moreLinkClick: (info) => {
			setup.onday(calendar.formatIso(info.date, true));
		},
		navLinks: true,
		navLinkDayClick: (date) => {
			setup.onday(calendar.formatIso(date, true));
		},
		slotEventOverlap: false,
		allDaySlot: false,
		slotHeaderFormat: { hour: '2-digit', minute: '2-digit', hour12: false },
		defaultTimedEventDuration: POINT_HEIGHT,
		height: 'auto',
		eventTimeFormat: { hour: '2-digit', minute: '2-digit', hour12: false },
		// Two events of one moment keep the order of the answer, never of their titles.
		eventOrder: 'start,-duration,allDay,position',
		datesSet: (info) => {
			setup.onrange(
				info.startStr.slice(0, 10),
				addDays(info.endStr.slice(0, 10), -1),
				info.view.title
			);
		},
		eventClick: (info) => {
			info.jsEvent.preventDefault();
			setup.onpick(info.event.id);
		}
	});

	calendar.render();

	return {
		show(events) {
			calendar.removeAllEvents();
			calendar.setOption(
				'allDaySlot',
				events.some((event) => event.allDay)
			);
			calendar.addEventSource(events);
		},
		remove() {
			calendar.destroy();
		}
	};
}
