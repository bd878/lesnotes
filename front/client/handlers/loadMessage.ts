import type { File } from '../api/models'
import type { FileWithMime } from '../types'
import type { Context } from '../types/context'

import apiError from '../utils/apiError'
import readMessage from '../api/readMessage'
import { EmptyMessage } from '../api/models/message'
import * as is from '../third_party/is';
import trace from '../utils/trace'

async function loadMessage(ctx: Context, next) {
	const id = ctx.state.messageID
	const name = ctx.state.messageName || ""
	const userID = parseInt(ctx.params.user) || 0
	const token = ctx.state.token

	let result

	if (is.notEmpty(token)) {
		if (is.notEmpty(id)) {
			result = await readMessage(token, 0 /* me */, id)
		} else if (is.notEmpty(name)) {
			result = await readMessage(token, 0 /* me */, 0, name /* public name */)
		}
	} else if (is.notEmpty(userID)) {
		if (is.notEmpty(id)) {
			result = await readMessage("", userID, id)
		}
	} else if (is.notEmpty(name)) {
		result = await readMessage("", 0 /* public */, 0, name /* public name */)
	} else if (is.notEmpty(id)) {
		result = await readMessage("", 0 /* public */, id)
	}

	if (is.notEmpty(result)) {
		if (result.error.error) {
			return apiError(ctx, result.error)
		}

		ctx.state.message = {
			...result.message,
			files: result.message.files.map(fileWithMime).sort(sortImagesFirst),
		}
	} else {
		ctx.state.message = { ...EmptyMessage, files: [] }
	}

	await next()
}

export default trace(loadMessage)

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
