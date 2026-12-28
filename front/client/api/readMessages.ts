import api from './api';
import models from './models';

async function readMessages(parentID: number, order: number, limit: number, offset: number) {
	let result = {
		error:       models.error(),
		messages:    [],
		paging:      models.paging(),
	}

	console.log("readMessages", "parentID", parentID, "order", order, "limit", limit, "offset", offset)

	try {
		const [response, error] = await api('/messages/v1/read', {
			queryParams: {
				parent: parentID,
				limit:  limit,
				order:  order,
				offset: offset,
			},
			method: "GET",
			credentials: 'include',
		});

		if (error.error) {
			result.error = models.error(error)
		} else {
			result.messages = response.messages.map(models.message)
			result.paging   = models.paging(response)
		}
	} catch (e) {
		result.error.error   = true
		result.error.status  = 500
		result.error.explain = e.toString()
	}

	return result;
}

export default readMessages;
