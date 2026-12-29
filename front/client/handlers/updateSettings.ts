import { languages, themes, fontSizes } from '../preferences'

async function updateSettings(ctx) {
	const { lang, theme, size, redirect } = ctx.request.body

	if (!languages.includes(lang) || !themes.includes(theme) || !fontSizes.includes(size)) {
		ctx.throw(400, "Invalid preferences")
	}

	if (typeof redirect !== "string" || !redirect.startsWith("/") || redirect.startsWith("//") || /[\\\x00-\x1f]/.test(redirect)) {
		ctx.throw(400, "Invalid return path")
	}

	// Nginx terminates HTTPS before forwarding the request to Koa.
	const secure = ctx.secure || HTTPS === "1" ? "; Secure" : ""

	for (const [name, value] of Object.entries({ lang, theme, size })) {
		ctx.append("Set-Cookie", `${name}=${value}; Path=/; Max-Age=31536000; HttpOnly; SameSite=Lax${secure}`)
	}

	ctx.redirect(redirect)
	ctx.status = 303
}

export default updateSettings
