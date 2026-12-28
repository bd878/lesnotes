import i18n from '../i18n'
import createHref from '../utils/href'
import type {IDLimitOffset} from '../types'
import { PublicUser } from '../api/models/user'
import * as is from '../third_party/is';

const defaultLimit = parseInt(LIMIT) || 10

async function getState(ctx, next) {
	ctx.log.info("--> getState")

	ctx.state.fontSize = getFontSize(ctx)
	ctx.state.lang = getLanguage(ctx)
	ctx.state.translate = i18n(ctx.state.lang)
	ctx.state.href = createHref(ctx.path, ctx.search)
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

function getSearchParams(ctx) {
	const params = new URLSearchParams(ctx.query)
	return {
		query: params.get("q"),
		id: params.get("id"),
		name: params.get("name"),
	}
}

function getToken(ctx): string {
	return ctx.cookies.get("token")
}

function getIsAuthed(ctx): boolean {
	const id = ctx.state.me?.ID
	return id > 0 && id !== PublicUser.ID
}

function getMessageID(ctx): number {
	return parseInt(ctx.params.idOrName) || 0
}

function getMessageName(ctx): string {
	return ctx.params.messageName || ctx.params.messageOrParentName || ""
}

function getParentName(ctx): string {
	return ctx.params.parentName || ctx.params.messageOrParentName || ""
}

function getFontSize(ctx) {
	switch (ctx.query.size) {
	case "small":
	case "medium":
	case "large":
		return ctx.query.size
	default:
		return "medium"
	}
}

function getLanguage(ctx) {
	switch (ctx.query.lang) {
	case "ru":
	case "en":
	case "fr":
	case "de":
		return ctx.query.lang;
	default:
		return ctx.acceptsLanguages(["ru", "en", "fr", "de"]) || "en"
	}
}

function getTheme(ctx) {
	switch (ctx.query.theme) {
	case "dark":
		return "dark"
	case "light":
		return "light"
	default:
		return "light"
	}
}

function getTranslation(ctx) {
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

function getMessageView(ctx) {
	switch (ctx.query.nav) {
	case "files":
	case "comments":
	case "trans":
		return ctx.query.nav
	default:
		return ""
	}
}

function getCwd(ctx) {
	const params = new URLSearchParams(ctx.request.search)

	return idLimitOffset([idOrName(params.get("cwd")), ...(params.get(params.get("cwd") || "0") || "").split(",").map(parseFloat).filter(v => !isNaN(v))])
}

function idLimitOffset(numbers: [IDOrName, ...number[]]): IDLimitOffset {
	const [{name: name, id: id}, limit = defaultLimit, offset = 0] = numbers
	return {id, name, limit, offset}
}

function getLeaves(ctx): IDLimitOffset[] {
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
