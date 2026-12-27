package main

import "testing"

func TestGenerateBlockChain(t *testing.T) {
	genesis := Block{Index: 0, Timestamp: "t0", Data: "创世区块", PrevHash: "0"}
	genesis.Hash = calculateHash(genesis)

	b1 := generateBlock(genesis, "第 1 块")
	b2 := generateBlock(b1, "第 2 块")
	if b1.Index != 1 || b2.Index != 2 {
		t.Fatalf("Index 不连续: %d, %d", b1.Index, b2.Index)
	}
	if b2.PrevHash != b1.Hash {
		t.Fatal("第 2 块的 PrevHash 应该指向第 1 块")
	}
}
