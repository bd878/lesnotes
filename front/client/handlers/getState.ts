import type { Href } from '../builders/builder'
import type { TreePage } from '../types'
import type { Context } from '../types/context'

import { languages } from '../preferences'
import i18n from '../i18n'
import { PublicUser } from '../api/models/user'
import trace from '../utils/trace'

async function getState(ctx: Context, next) {
	ctx.state.href = getHref(ctx)
	ctx.state.fontSize = "medium"
	ctx.state.lang = ctx.acceptsLanguages(languages) || "en"
	ctx.state.translate = i18n(ctx.state.lang)
	ctx.state.theme = "light"
	ctx.state.nav = getMessageView(ctx)
	ctx.state.trans = getTranslation(ctx)
	ctx.state.messageID = getMessageID(ctx)
	ctx.state.messageName = getMessageName(ctx)
	ctx.state.parentName = getParentName(ctx)
	ctx.state.leaves = getLeaves(ctx)
	ctx.state.token = getToken(ctx)
	ctx.state.isAuthed = getIsAuthed(ctx)
	ctx.state.search = getSearchParams(ctx)

	await next()
}

function getHref(ctx: Context): Href {
	const { path: currentPath, search } = ctx

	return (path = currentPath, changes) => {
		if (!changes) {
			return path + search
		}

		const params = new URLSearchParams(search)

		for (const [key, value] of Object.entries(changes)) {
			if (value === null) {
				params.delete(key)
			} else {
				params.set(key, value)
			}
		}

		return params.size ? path + "?" + params.toString() : path
	}
}

function getSearchParams(ctx: Context) {
	const params = new URLSearchParams(ctx.query)
	return {
		query: params.get("q") || "",
		id: parseInt(params.get("id")) || 0,
		name: params.get("name") || "",
	}
}

function getToken(ctx: Context): string {
	return ctx.cookies.get("token")
}

function getIsAuthed(ctx: Context): boolean {
	if (ctx.state.session) {
		return ctx.state.session.expired === false
	}

	const id = ctx.state.me?.ID
	return id > 0 && id !== PublicUser.ID
}

function getMessageID(ctx: Context): number {
	return parseInt(ctx.params.idOrName) || 0
}

function getMessageName(ctx: Context): string {
	return ctx.params.messageName || ctx.params.messageOrParentName || ""
}

function getParentName(ctx: Context): string {
	return ctx.params.parentName || ctx.params.messageOrParentName || ""
}

function getTranslation(ctx: Context) {
	const [lang = "", mode = ""] = ((new URLSearchParams(ctx.request.search)).get("trans") || "").split(",")
	const result = { lang: "", mode: "" }

	switch (lang) {
	case "ru":
	case "en":
	case "fr":
	case "de":
		result.lang = lang
		break
	case "new":
		result.mode = "new"
		break;
	}

	switch (mode) {
	case "edit":
	case "view":
		result.mode = mode
		break
	}

	return result
}

function getMessageView(ctx: Context) {
	switch (ctx.query.nav) {
	case "files":
	case "comments":
	case "trans":
		return ctx.query.nav
	default:
		return ""
	}
}

function getLeaves(ctx: Context): TreePage[] {
	const pages: TreePage[] = []

	for (const [key, value] of new URLSearchParams(ctx.request.search)) {
		if (!/^\d+$/.test(key) || !/^\d+,\d+,\d+$/.test(value)) {
			continue
		}

		const id = Number(key)
		const parts = value.split(",").map(Number)
		if (!Number.isSafeInteger(id) || !parts.every(Number.isSafeInteger)) {
			continue
		}

		const [anchor, before, after] = parts
		pages.push({ id, anchor, before, after })
	}

	return pages
}

export default trace(getState);
