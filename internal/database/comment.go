package database

import (
	"forum-authentication/internal/models"
)

func CreateComment(postID, userID int, content string) (int64, error) {
	res, err := DB.Exec(
		"INSERT INTO comments (post_id, user_id, content) VALUES (?, ?, ?)",
		postID, userID, content,
	)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func CommentsByPostID(postID int, currentUserID int) ([]models.Comment, error) {
	rows, err := DB.Query(`
		SELECT c.id, c.post_id, c.user_id, u.username, c.content, c.created_at
		FROM comments c
		JOIN users u ON c.user_id = u.id
		WHERE c.post_id = ?
		ORDER BY c.created_at ASC
	`, postID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []models.Comment
	for rows.Next() {
		var com models.Comment
		var t string
		if err := rows.Scan(&com.ID, &com.PostID, &com.UserID, &com.Username, &com.Content, &t); err != nil {
			return nil, err
		}
		com.CreatedAt = parseDateTime(t)
		com.Likes, com.Dislikes, _ = CommentLikeCounts(com.ID)
		if currentUserID > 0 {
			com.UserVote, _ = UserCommentVote(currentUserID, com.ID)
		}
		list = append(list, com)
	}
	return list, rows.Err()
}

func CommentLikeCounts(commentID int) (likes, dislikes int, err error) {
	_ = DB.QueryRow("SELECT COALESCE(SUM(CASE WHEN value = 1 THEN 1 ELSE 0 END), 0), COALESCE(SUM(CASE WHEN value = -1 THEN 1 ELSE 0 END), 0) FROM comment_likes WHERE comment_id = ?", commentID).Scan(&likes, &dislikes)
	return likes, dislikes, nil
}

func UserCommentVote(userID, commentID int) (int, error) {
	var v int
	err := DB.QueryRow("SELECT value FROM comment_likes WHERE user_id = ? AND comment_id = ?", userID, commentID).Scan(&v)
	if err != nil {
		return 0, nil
	}
	return v, nil
}
