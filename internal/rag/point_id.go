package rag

import (
	"strconv"

	"github.com/google/uuid"
)

var chunkPintNamespace = uuid.MustParse("08836c82-c2c6-477a-bed3-6d8a176b9fbc")

func ChunkPointID(revision string, chunkIndex int) string {

	name := revision + ":" + strconv.Itoa(chunkIndex)
	return uuid.NewSHA1(chunkPintNamespace, []byte(name)).String()
}
