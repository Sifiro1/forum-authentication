package database

func SetPostLike(userID, postID int, value int) error {
	_, err := DB.Exec(
		"INSERT OR REPLACE INTO post_likes (user_id, post_id, value) VALUES (?, ?, ?)",
		userID, postID, value,
	)
	return err
}

func SetCommentLike(userID, commentID int, value int) error {
	_, err := DB.Exec(
		"INSERT OR REPLACE INTO comment_likes (user_id, comment_id, value) VALUES (?, ?, ?)",
		userID, commentID, value,
	)
	return err
}
