import api from './api'

export default async function uploadFile(file: any) {
	const body = new FormData()

	if (file) {
		body.append("file", file, file.name)
	}

	const result = await api("/files/v1/upload", {
		body,
		credentials: "include",
		referrer: "",
	})

	if (result.error.error) {
		return result
	}

	return {
		ID: result.response.id,
		name: result.response.name,
		error: result.error,
	}
}
