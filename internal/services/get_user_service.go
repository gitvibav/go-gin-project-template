package services

func GetUserByID(id string) map[string]string {
	return map[string]string {
		"id": id,
		"name": "Vibav Mahendran",
	}
}