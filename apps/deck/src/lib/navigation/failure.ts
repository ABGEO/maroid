/** The heading and the sentence that a failed page shows. */
export interface FailureCopy {
	title: string;
	message: string;
}

// The router answers an address that matches no route with the bare title, and an
// unexpected throw with this message. Neither tells the person more than the heading.
const ROUTER_MESSAGE = 'internal error';

function isGeneric(message: string, title: string): boolean {
	const lowered = message.toLowerCase();

	return lowered === title.toLowerCase() || lowered === ROUTER_MESSAGE;
}

/** The copy of a failed page. */
export function failureCopy(status: number, message: string | undefined): FailureCopy {
	const notFound = status === 404;
	const title = notFound ? 'Not found' : 'Something went wrong';

	if (message && !isGeneric(message, title)) {
		return { title, message };
	}

	return { title, message: notFound ? 'Nothing lives at this address.' : 'Reload the page.' };
}
