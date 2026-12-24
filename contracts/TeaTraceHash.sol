// SPDX-License-Identifier: MIT
pragma solidity ^0.8.0;

/**
 * TeaTraceHash —— 信阳毛尖茶叶溯源哈希存证合约
 * 对应论文 6.3.2 Solidity 核心合约实现
 * 采用「原始数据存 MySQL、哈希值上链」的轻量化存证方案
 */
contract TeaTraceHash {
    // 存储批次对应的溯源哈希值
    mapping(string => string) public traceHash;
    // 存储上链时间戳
    mapping(string => uint256) public chainTime;

    event HashSaved(string indexed batchId, string hashData, uint256 blockTime, address operator);

    // 数据上链存证：保存批次哈希与时间
    function saveHash(string memory batchId, string memory hashData) public {
        require(bytes(batchId).length > 0, unicode"批次ID不能为空");
        require(bytes(hashData).length == 64, unicode"哈希格式不正确");
        // 防止同一批次重复上链
        require(bytes(traceHash[batchId]).length == 0, unicode"该批次已上链");
        traceHash[batchId] = hashData;
        chainTime[batchId] = block.timestamp;
        emit HashSaved(batchId, hashData, block.timestamp, msg.sender);
    }

    // 查询链上哈希数据
    function getHash(string memory batchId) public view returns (string memory, uint256) {
        return (traceHash[batchId], chainTime[batchId]);
    }
}
