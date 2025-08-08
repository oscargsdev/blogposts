package blogposts

import "testing/fstest"

type Post struct{}

func NewPostFromFS(fileSystem fstest.MapFS) []Post {
	return nil
}
