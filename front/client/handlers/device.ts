import type { Context } from '../types/context'

type Handler = (ctx: Context, next: any) => Promise<any>

export function desktopOnly(handler: Handler) {
	return (ctx: Context, next) => ctx.userAgent.isMobile ? next() : handler(ctx, next)
}

export function mobileOnly(handler: Handler) {
	return (ctx: Context, next) => ctx.userAgent.isMobile ? handler(ctx, next) : next()
}
