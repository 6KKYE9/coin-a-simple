package main

import "testing"

func TestCalculateHashIsDeterministic(t *testing.T) {
	b := Block{Index: 1, Timestamp: "2026-01-01", Data: "转账 10 枚", PrevHash: "abc"}
	if calculateHash(b) != calculateHash(b) {
		t.Fatal("同一个区块算两次哈希应该一样")
	}
	other := b
	other.Data = "转账 20 枚"
	if calculateHash(b) == calculateHash(other) {
		t.Fatal("数据变了哈希也应该变")
	}
}

func TestGenerateBlockLinksPrevHash(t *testing.T) {
	genesis := Block{Index: 0, Timestamp: "t0", Data: "Genesis", PrevHash: "0"}
	genesis.Hash = calculateHash(genesis)

	next := generateBlock(genesis, "第二块")
	if next.Index != genesis.Index+1 {
		t.Fatalf("Index = %d, 想要 %d", next.Index, genesis.Index+1)
	}
	if next.PrevHash != genesis.Hash {
		t.Fatalf("PrevHash = %q, 想要 %q", next.PrevHash, genesis.Hash)
	}
	if next.Hash != calculateHash(next) {
		t.Fatal("新区块的 Hash 应该等于对它自己算出来的哈希")
	}
}
