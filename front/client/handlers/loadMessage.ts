import type { File } from '../api/models'
import type { FileWithMime } from '../types'
import type { Context } from '../types/context'

import readMessageJson, { EmptyReadMessage } from '../api/readMessageJson';
import * as is from '../third_party/is';

async function loadMessage(ctx: Context, next) {
	const id = ctx.state.messageID
	const name = ctx.state.messageName || ""
	const userID = parseInt(ctx.params.user) || 0
	const token = ctx.state.token

	ctx.log.info("--> loadMessage")

	let result: typeof EmptyReadMessage

	if (is.notEmpty(token)) {
		if (is.notEmpty(id)) {
			result = await readMessageJson(token, 0 /* me */, id)
		} else if (is.notEmpty(name)) {
			result = await readMessageJson(token, 0 /* me */, 0, name /* public name */)
		}
	} else if (is.notEmpty(userID)) {
		if (is.notEmpty(id)) {
			result = await readMessageJson("", userID, id)
		}
	} else if (is.notEmpty(name)) {
		result = await readMessageJson("", 0 /* public */, 0, name /* public name */)
	} else if (is.notEmpty(id)) {
		result = await readMessageJson("", 0 /* public */, id)
	}

	if (is.notEmpty(result)) {
		if (result.error.error) {
			ctx.log.error(result.error)
			ctx.body = "error"
			ctx.status = 400;
			return;
		}

		ctx.state.message = {
			...result.message,
			files: result.message.files.map(fileWithMime).sort(sortImagesFirst),
		}
	} else {
		ctx.state.message = { ...EmptyReadMessage.message, files: [] }
	}

	await next()

	ctx.log.info("<-- loadMessage")
}

export default loadMessage

function fileWithMime(file: File, index: number, arr: File[]): FileWithMime {
	const result = {
		...file,
		isDocument: false,
		isImage:    false,
		isAudio:    false,
		isVideo:    false,
		isText:     false,
		isFile:     false,
	}

	if (file.mime.includes("image")) {
		result.isImage = true
	} else if (file.mime.includes("pdf")) {
		result.isDocument = true
	} else {
		result.isFile = true
	}

	return result
}

function sortImagesFirst(fileA: FileWithMime, fileB: FileWithMime): number {
	if (fileA.isImage && fileB.isImage) {
		return 0
	}
	if (fileA.isImage && (fileA.isImage != fileB.isImage)) {
		return -1
	}
	return 1
}
