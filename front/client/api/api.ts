import type { Error as ApiError } from './models/error'

import {
	CodeRequestFailed,
	CodeResponseReadFailed,
	CodeInvalidResponse,
	CodeRequestTimeout,
	CodeHTTPError,
} from './models/codes'

const protocol = HTTPS || ENV?.includes("prod") || ENV?.includes("stage") ? "https" : "http"
const baseURL = `${protocol}://${BACKEND_URL}`

function failure(status: number, code: number, explain: string, human = "") {
	const error: ApiError = { error: true, status, code, explain, human }

	return { error }
}

export default async function api(path: string, options: any): Promise<any> {
	const { body, headers, timeout = 100000, ...rest } = options
	const form = body instanceof FormData

	let res: Response
	try {
		res = await fetch(baseURL + path, {
			method: "POST",
			...rest,
			headers: form ? headers : { "Content-Type": "application/json", ...headers },
			body: form ? body : JSON.stringify(body),
			signal: AbortSignal.timeout(timeout),
		})
	} catch (e) {
		if (e.name === "TimeoutError") {
			return failure(504, CodeRequestTimeout, "request timed out")
		}

		return failure(503, CodeRequestFailed, "request failed")
	}

	let value
	try {
		value = await res.json()
	} catch (e) {
		if (e.name === "TimeoutError") {
			return failure(504, CodeRequestTimeout, "request timed out")
		}

		if (!(e instanceof SyntaxError)) {
			return failure(res.ok ? 502 : res.status, CodeResponseReadFailed, "failed to read response")
		}

		if (res.ok) {
			return failure(502, CodeInvalidResponse, "invalid JSON response")
		}
	}

	if (!res.ok) {
		const detail = value?.error
		if (typeof detail?.code !== "number") {
			return failure(res.status, CodeHTTPError, "HTTP error: " + res.statusText)
		}

		return failure(res.status, detail.code, detail.explain, detail.human)
	}

	if (value?.response === undefined) {
		return failure(502, CodeInvalidResponse, "missing response")
	}

	const error: ApiError = { error: false, status: res.status, code: 0, explain: "", human: "" }

	return { response: value.response, error }
}
