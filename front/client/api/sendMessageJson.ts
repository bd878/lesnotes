import api from './api';
import models from './models';

async function sendMessageJson(token: string, text: string, title: string, fileIDs: number[], parentID: number, isPrivate: boolean) {
	let result = {
		error:   models.error(),
		message: models.message(),
	}

	console.log("sendMessageJson", "token", token, "text", text, "title", title, "file_ids", fileIDs, "parentID", parentID, "is_private", isPrivate)

	try {
		const [response, error] = await api("/messages/v2/send", {
			method: "POST",
			body: {
				token: token,
				req: {
					text:       text,
					title:      title,
					parent:    parentID,
					file_ids:   fileIDs,
					private:    isPrivate,
				},
			},
		});

		if (error.error) {
			result.error = models.error(error)
		} else {
			result.message = models.message(response.message)
		}

	} catch (e) {
		result.error.error    = true
		result.error.status   = 500
		result.error.explain  = e.toString()
	}

	return result
}

export default sendMessageJson
