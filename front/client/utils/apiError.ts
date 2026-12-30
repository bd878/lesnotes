import type { Error as ApiError } from '../api/models/error'
import type { Context } from '../types/context'

export default function apiError(ctx: Context, error: ApiError) {
	ctx.log.error(error)
	ctx.status = error.status >= 400 && error.status < 600 ? error.status : 502
}
