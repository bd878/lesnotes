import type { Error as ApiError } from './models/error';

const methodsWithBody = [
	'POST', 'PUT', 'DELETE', 'PATCH',
]

let proto = "http";
if (ENV && (ENV.includes("prod") || ENV.includes("stage"))) {
	proto = "https"
}
if (HTTPS && (HTTPS !== "")) {
	proto = "https"
}

function getFullUrl(url: string, isFullUrl: boolean) {
	return isFullUrl ? url : `${proto}://${BACKEND_URL}${url}`;
}

function getFileDownloadUrl(url: string) {
	return getFullUrl(url, false);
}

function appendQueryParams(url: string, queryParams): string {
	if (!queryParams)
		return url;
	if (!(queryParams instanceof URLSearchParams))
		return url;
	if (queryParams.size == 0)
		return url;

	return url + "?" + queryParams.toString();
}

function prepareBody(body, method) {
	if (!methodsWithBody.includes(method))
		return;

	if (body instanceof URLSearchParams || body instanceof FormData)
		return body;

	return JSON.stringify(body);
}

function getOptions(props): any {
	const {
		headers,
		body,
		method,
		credentials,
		referrer,
		referrerPolicy,
		timeout = 100000,
	} = props;

	return {
		headers: new Headers({ ...headers }),
		body: prepareBody(body, method),
		method,
		credentials,
		referrer,
		referrerPolicy,
		signal: AbortSignal.timeout(timeout),
	};
}

export {getFileDownloadUrl};

function failure(status: number, code: number, explain: string, human = ""): [null, ApiError] {
	return [null, { error: true, status, code, explain, human }];
}

export default async function api(url: string, props: any = {}): Promise<[any, ApiError]> {
	const { isFullUrl = false, queryParams } = props;

	let fullUrl = getFullUrl(url, isFullUrl);
	fullUrl = appendQueryParams(fullUrl, new URLSearchParams(queryParams));
	const options = getOptions(props);

	let res: Response;
	try {
		res = await fetch(fullUrl, options);
	} catch (e) {
		if (e.name === 'TimeoutError') {
			return failure(500, 995, "request timed out");
		}

		return failure(500, 991, e.toString());
	}

	let text: string;
	try {
		text = await res.text();
	} catch (e) {
		return failure(res.ok ? 500 : res.status, 992, e.toString());
	}

	let value;
	try {
		value = JSON.parse(text);
	} catch {
		if (res.ok) {
			return failure(res.status, 993, text);
		}
	}

	// Older servers can also return an error body with HTTP 200.
	if (typeof value?.error?.code === "number") {
		const { code, explain, human } = value.error;
		return failure(res.status, code, explain, human);
	}

	if (!res.ok) {
		return failure(res.status, 996, 'HTTP error: ' + res.statusText);
	}

	if (value?.response === undefined) {
		return failure(res.status, 993, text);
	}

	return [value.response, {
		error: false,
		status: res.status,
		explain: "",
		code: 994,
		human: "",
	}];
}
