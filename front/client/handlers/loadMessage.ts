import type { File } from '../api/models'
import type { FileWithMime } from '../types'
import type { Context } from '../types/context'

import apiError from '../utils/apiError'
import readMessage from '../api/readMessage'
import { EmptyMessage } from '../api/models/message'
import trace from '../utils/trace'

async function loadMessage(ctx: Context, next) {
	const id = ctx.state.messageID
	const name = ctx.state.messageName || ""

	if (id || name) {
		const result = await readMessage(ctx.state.token || "", id, name)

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
