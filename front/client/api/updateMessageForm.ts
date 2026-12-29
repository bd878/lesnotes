import api from './api';
import * as is from '../third_party/is'

export default function updateMessageForm(id: number, text?: string, title?: string, name?: string, fileIDs?: number[], isPublic?: boolean) {
	const form = new FormData()

	if (is.notUndef(text)) {
		form.append("text", text);
	}

	if (id) {
		form.append("id", `${id}`);
	}

	if (is.notUndef(title)) {
		form.append("title", title);
	}

	if (is.notUndef(name)) {
		form.append("name", name);
	}

	if (fileIDs) {
		form.append("file_ids", JSON.stringify(fileIDs))
	}

	if (is.notUndef(isPublic)) {
		form.append("public", `${isPublic}`)
	}

	return api("/messages/v1/update", {
		body: form,
		credentials: "include",
	})
}
