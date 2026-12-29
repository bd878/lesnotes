import type { Error as ApiError } from './models/error'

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
			return failure(500, 995, "request timed out")
		}

		return failure(500, 991, "request failed")
	}

	let value
	try {
		value = await res.json()
	} catch (e) {
		if (!(e instanceof SyntaxError)) {
			return failure(res.ok ? 500 : res.status, 992, "failed to read response")
		}

		if (res.ok) {
			return failure(res.status, 993, "invalid JSON response")
		}
	}

	// Older servers can return an error body with HTTP 200.
	if (typeof value?.error?.code === "number") {
		const { code, explain, human } = value.error

		return failure(res.status, code, explain, human)
	}

	if (!res.ok) {
		return failure(res.status, 996, "HTTP error: " + res.statusText)
	}

	if (value?.response === undefined) {
		return failure(res.status, 993, "missing response")
	}

	const error: ApiError = { error: false, status: res.status, code: 0, explain: "", human: "" }

	return { response: value.response, error }
}
