import type { Href } from '../builders/builder'
import type {IDLimitOffset} from '../types'
import type { Context } from '../types/context'

import { languages, themes, fontSizes } from '../preferences'
import i18n from '../i18n'
import { PublicUser } from '../api/models/user'
import * as is from '../third_party/is';

const defaultLimit = parseInt(LIMIT) || 10

async function getState(ctx: Context, next) {
	ctx.log.info("--> getState")

	ctx.state.href = getHref(ctx)
	ctx.state.fontSize = getFontSize(ctx)
	ctx.state.lang = getLanguage(ctx)
	ctx.state.translate = i18n(ctx.state.lang)
	ctx.state.theme = getTheme(ctx)
	ctx.state.nav = getMessageView(ctx)
	ctx.state.trans = getTranslation(ctx)
	ctx.state.cwd = getCwd(ctx)
	ctx.state.messageID = getMessageID(ctx)
	ctx.state.messageName = getMessageName(ctx)
	ctx.state.parentName = getParentName(ctx)
	ctx.state.leaves = getLeaves(ctx)
	ctx.state.token = getToken(ctx)
	ctx.state.isAuthed = getIsAuthed(ctx)
	ctx.state.search = getSearchParams(ctx)

	await next()

	ctx.log.info("<-- getState")
}

function getHref(ctx: Context): Href {
	const { path: currentPath, search } = ctx

	return (path = currentPath, changes) => {
		if (!changes) return path + search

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

function getFontSize(ctx: Context) {
	const size = ctx.cookies.get("size")

	return fontSizes.includes(size) ? size : "medium"
}

function getLanguage(ctx: Context) {
	const lang = ctx.cookies.get("lang")

	return languages.includes(lang) ? lang : ctx.acceptsLanguages(languages) || "en"
}

function getTheme(ctx: Context) {
	const theme = ctx.cookies.get("theme")

	return themes.includes(theme) ? theme : "light"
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

function getCwd(ctx: Context) {
	const params = new URLSearchParams(ctx.request.search)

	return idLimitOffset([idOrName(params.get("cwd")), ...(params.get(params.get("cwd") || "0") || "").split(",").map(parseFloat).filter(v => !isNaN(v))])
}

function idLimitOffset(numbers: [IDOrName, ...number[]]): IDLimitOffset {
	const [{name: name, id: id}, limit = defaultLimit, offset = 0] = numbers
	return {id, name, limit, offset}
}

function getLeaves(ctx: Context): IDLimitOffset[] {
	const result = []

	for (const [key, value] of new URLSearchParams(ctx.request.search)) {
		const messageID = parseInt(key)
		if (!isNaN(messageID)) {
			result.push(idLimitOffset([{id: messageID}, ...(value || "").split(",").map(parseFloat).filter(v => !isNaN(v))]))
		}
	}

	return result
}

interface IDOrName {
	id?: number;
	name?: string;
}

const EmptyIdOrName = {id: 0, name: ""}

function idOrName(str: string): { id?: number; name?: string } {
	if (is.empty(str)) {
		return EmptyIdOrName
	}

	const maybeID = parseInt(str)

	if (isNaN(maybeID)) {
		return {name: str}
	}

	return {id: maybeID}
}

export default getState;
