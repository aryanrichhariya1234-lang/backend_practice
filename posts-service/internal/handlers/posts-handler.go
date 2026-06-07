package handlers

import (
	"context"
	"log"
	"net/http"
	"time"

	"github.com/aryanrichhariya1234-lang/backend-practice/posts-service/internal/config"
	"github.com/aryanrichhariya1234-lang/backend-practice/posts-service/pkg/utils"
	"go.mongodb.org/mongo-driver/v2/bson"
)

func GetAllPosts(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*10)
	defer cancel()

	collection := config.DB.Collection("posts")

	cursor, err := collection.Find(ctx, bson.M{})
	if err != nil {
		log.Println("Can't find posts ", err)
		utils.JSON(w, http.StatusInternalServerError, map[string]interface{}{
			"status": "error",
			"error":  err,
		})
		return

	}
	defer cursor.Close(context.Background())

	var posts []bson.M
	err = cursor.All(ctx, &posts)
	if err != nil {
		utils.JSON(w, http.StatusInternalServerError, map[string]interface{}{
			"status": "error", "message": "Failed to parse posts",
		})
		return
	}

	utils.JSON(w, http.StatusOK, map[string]interface{}{
		"status": "success", "data": posts,
	})

}
