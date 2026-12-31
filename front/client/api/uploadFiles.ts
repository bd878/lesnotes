import uploadFile from './uploadFile'

export default async function uploadFiles(files: File[]) {
	const responses = await Promise.all(files.map(uploadFile))
	const fileIDs = []

	for (const response of responses) {
		if (response.error.error) {
			return response
		}

		fileIDs.push(response.ID)
	}

	return { fileIDs, error: null }
}
