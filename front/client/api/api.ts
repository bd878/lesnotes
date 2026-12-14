import i18n from '../i18n';
import * as is from '../third_party/is'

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

export default function api(url, props: any = {}): Promise<any> {
	const { isFullUrl = false, queryParams } = props;

	let fullUrl = getFullUrl(url, isFullUrl);
	fullUrl = appendQueryParams(fullUrl, new URLSearchParams(queryParams));
	const options = getOptions(props);

	return fetch(fullUrl, options)
		.then(res => {
			if (!res.ok) {
				console.error(res)

				return Promise.resolve([null, {
					error: true,
					status: res.status,
					explain: 'HTTP error: ' + res.statusText,
					code: 996,
					human: "",
				}])
			}

			return res
				.text()
				.then(text => {
					try {
						const value = JSON.parse(text);

						if (is.notEmpty(value.error)) {
							return Promise.resolve([null, {
								error:   true,
								status:  res.status,
								explain: value.error.explain,
								code:    value.error.code,
								human:   value.error.human,
							}])
						} else {
							return Promise.resolve([value.response, {
								error:   false,
								status:  res.status,
								explain: "",
								code:    994,
								human:   "",
							}])
						}
					} catch (e) {
						console.log(e)
						return Promise.resolve([null, {
							error:   true,
							status:  res.status,
							explain: text,
							code:    993,
							human:   "",
						}])
					}
				})
				.catch(e => {
					console.log(e)
					return Promise.resolve([null, {
						error:   true,
						status:  500,
						code:    992,
						explain: e.toString(),
					}])
				})
			}
		)
		.catch(e => {
			console.log(e)

			if (e.name == 'TimeoutError') {
				return Promise.resolve([null, {
					error: true,
					status: 500,
					code: 995,
					explain: "request timed out",
				}])
			}

			return Promise.resolve([null, {
				error:   true,
				status:  500,
				code:    991,
				explain: e.toString(),
			}])
		});
}
