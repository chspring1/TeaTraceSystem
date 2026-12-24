package chain

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// 与论文 3.1 / 3.3 / 7.1.2 对应：4 节点本地轻量化联盟链，PBFT 式多数节点共识（3/4 通过）
const ContractAddress = "0x54656154726163654861736800000000000000000001"
const Quorum = 3

type Node struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Role    string `json:"role"`
	Address string `json:"address"`
	Online  bool   `json:"online"`
}

type Tx struct {
	BatchID   string `json:"batch_id"`
	HashData  string `json:"hash_data"`
	Operator  string `json:"operator"`
	Timestamp int64  `json:"timestamp"`
}

type Block struct {
	Index     int      `json:"index"`
	Timestamp int64    `json:"timestamp"`
	PrevHash  string   `json:"prev_hash"`
	Tx        Tx       `json:"tx"`
	Approvals []string `json:"approvals"`
	Hash      string   `json:"hash"`
	TxHash    string   `json:"tx_hash"`
}

type ledgerData struct {
	ContractAddress string  `json:"contract_address"`
	Nodes           []Node  `json:"nodes"`
	Blocks          []Block `json:"blocks"`
}

// Ledger 本地联盟链账本（哈希链式 + 多节点共识 + 重复上链拦截）
type Ledger struct {
	mu   sync.Mutex
	path string
	data ledgerData
}

func DefaultNodes() []Node {
	return []Node{
		{ID: "node-1", Name: "茶企节点", Role: "TeaEnterprise", Address: "0x1111111111111111111111111111111111111111", Online: true},
		{ID: "node-2", Name: "监管节点", Role: "Regulator", Address: "0x2222222222222222222222222222222222222222", Online: true},
		{ID: "node-3", Name: "合作社节点", Role: "Cooperative", Address: "0x3333333333333333333333333333333333333333", Online: true},
		{ID: "node-4", Name: "检测机构节点", Role: "Inspection", Address: "0x4444444444444444444444444444444444444444", Online: true},
	}
}

func HashOf(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

func New(path string) (*Ledger, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return nil, err
	}
	l := &Ledger{path: path}
	raw, err := os.ReadFile(path)
	if err == nil && len(raw) > 0 {
		if err := json.Unmarshal(raw, &l.data); err != nil {
			return nil, fmt.Errorf("账本文件损坏: %w", err)
		}
		if len(l.data.Nodes) > 0 && len(l.data.Blocks) > 0 {
			return l, nil
		}
	}
	l.data = ledgerData{ContractAddress: ContractAddress, Nodes: DefaultNodes(), Blocks: []Block{}}
	genesis := Block{
		Index:     0,
		Timestamp: time.Now().Unix(),
		PrevHash:  strings.Repeat("0", 64),
		Tx:        Tx{BatchID: "GENESIS", HashData: strings.Repeat("0", 64), Operator: "system"},
		Approvals: []string{"node-1", "node-2", "node-3", "node-4"},
	}
	genesis.Hash = blockHash(genesis)
	genesis.TxHash = HashOf([]byte(fmt.Sprintf("genesis-%d", genesis.Timestamp)))
	l.data.Blocks = append(l.data.Blocks, genesis)
	if err := l.persist(); err != nil {
		return nil, err
	}
	return l, nil
}

func blockHash(b Block) string {
	payload, _ := json.Marshal(struct {
		Index     int      `json:"index"`
		Timestamp int64    `json:"timestamp"`
		PrevHash  string   `json:"prev_hash"`
		Tx        Tx       `json:"tx"`
		Approvals []string `json:"approvals"`
	}{b.Index, b.Timestamp, b.PrevHash, b.Tx, b.Approvals})
	return HashOf(payload)
}

func (l *Ledger) persist() error {
	raw, err := json.MarshalIndent(l.data, "", "  ")
	if err != nil {
		return err
	}
	tmp := l.path + ".tmp"
	if err := os.WriteFile(tmp, raw, 0644); err != nil {
		return err
	}
	return os.Rename(tmp, l.path)
}

// SaveHash 模拟 Go 后端调用 Solidity 合约 saveHash(batchId, hashData)
func (l *Ledger) SaveHash(batchID, hashData, operator string) (string, int64, error) {
	l.mu.Lock()
	defer l.mu.Unlock()

	if batchID == "" {
		return "", 0, errors.New("批次ID不能为空")
	}
	if len(hashData) != 64 {
		return "", 0, errors.New("哈希格式不正确")
	}
	if _, _, ok := l.GetHash(batchID); ok {
		return "", 0, errors.New("该批次已上链")
	}

	last := l.data.Blocks[len(l.data.Blocks)-1]
	blk := Block{
		Index:     last.Index + 1,
		Timestamp: time.Now().Unix(),
		PrevHash:  last.Hash,
		Tx:        Tx{BatchID: batchID, HashData: hashData, Operator: operator, Timestamp: time.Now().Unix()},
		Approvals: []string{},
	}
	// 4 个节点各自校验并投票，达到 3/4 多数即达成共识（PBFT: 3f+1 节点容忍 f=1 个故障节点）
	for _, n := range l.data.Nodes {
		if !n.Online {
			continue
		}
		if blk.PrevHash != last.Hash || len(blk.Tx.HashData) != 64 || blk.Tx.BatchID == "" {
			continue
		}
		blk.Approvals = append(blk.Approvals, n.ID)
	}
	if len(blk.Approvals) < Quorum {
		return "", 0, fmt.Errorf("共识未达成：仅 %d/%d 节点通过", len(blk.Approvals), Quorum)
	}
	blk.Hash = blockHash(blk)
	blk.TxHash = HashOf([]byte(fmt.Sprintf("%s-%s-%d", batchID, hashData, blk.Timestamp)))
	l.data.Blocks = append(l.data.Blocks, blk)
	if err := l.persist(); err != nil {
		return "", 0, err
	}
	return blk.TxHash, blk.Timestamp, nil
}

// GetHash 模拟调用合约 getHash(batchId)
func (l *Ledger) GetHash(batchID string) (string, int64, bool) {
	for i := len(l.data.Blocks) - 1; i >= 0; i-- {
		if l.data.Blocks[i].Tx.BatchID == batchID {
			return l.data.Blocks[i].Tx.HashData, l.data.Blocks[i].Timestamp, true
		}
	}
	return "", 0, false
}

// VerifyChain 校验链式哈希完整性
func (l *Ledger) VerifyChain() (bool, []string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.verifyChainLocked()
}

func (l *Ledger) verifyChainLocked() (bool, []string) {
	issues := []string{}
	for i := 1; i < len(l.data.Blocks); i++ {
		b := l.data.Blocks[i]
		if b.PrevHash != l.data.Blocks[i-1].Hash {
			issues = append(issues, fmt.Sprintf("区块 #%d 前序哈希不匹配", b.Index))
		}
		if b.Hash != blockHash(b) {
			issues = append(issues, fmt.Sprintf("区块 #%d 哈希校验失败", b.Index))
		}
		if len(b.Approvals) < Quorum {
			issues = append(issues, fmt.Sprintf("区块 #%d 共识节点不足", b.Index))
		}
	}
	return len(issues) == 0, issues
}

func (l *Ledger) Snapshot() map[string]interface{} {
	l.mu.Lock()
	defer l.mu.Unlock()
	ok, issues := l.verifyChainLocked()
	return map[string]interface{}{
		"contract_address": l.data.ContractAddress,
		"nodes":            l.data.Nodes,
		"quorum":           Quorum,
		"block_count":      len(l.data.Blocks),
		"chain_valid":      ok,
		"issues":           issues,
		"blocks":           l.data.Blocks,
	}
}
