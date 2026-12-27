package main

import (
	"strings"
	"testing"
)

func TestMineBlockMeetsDifficulty(t *testing.T) {
	genesis := Block{Index: 0, Timestamp: "t0", Data: "创世块", PrevHash: "0"}
	genesis.Hash = calculateHash(genesis)

	// 测试用难度 2，出块快；生产代码里是 6
	b := mineBlock(genesis, "测试块", 2)
	if !strings.HasPrefix(b.Hash, "00") {
		t.Fatalf("Hash = %s, 应该以 00 开头", b.Hash)
	}
	if b.Hash != calculateHash(b) {
		t.Fatal("Hash 和区块内容对不上，Nonce 可能没算进去")
	}
	if b.PrevHash != genesis.Hash {
		t.Fatal("PrevHash 应该指向上一个块")
	}
}
