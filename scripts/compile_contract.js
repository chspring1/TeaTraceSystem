// 编译 TeaTraceHash.sol，输出 ABI 与字节码供 Go 后端 / Remix 部署使用
const fs = require('fs');
const path = require('path');
const solc = require('solc');

const root = path.resolve(__dirname, '..');
const src = fs.readFileSync(path.join(root, 'contracts', 'TeaTraceHash.sol'), 'utf8');
const input = {
  language: 'Solidity',
  sources: { 'TeaTraceHash.sol': { content: src } },
  settings: { outputSelection: { '*': { '*': ['abi', 'evm.bytecode.object'] } } }
};
const out = JSON.parse(solc.compile(JSON.stringify(input)));
if (out.errors && out.errors.some(e => e.severity === 'error')) {
  console.error(out.errors.filter(e => e.severity === 'error').map(e => e.formattedMessage).join('\n'));
  process.exit(1);
}
const c = out.contracts['TeaTraceHash.sol'].TeaTraceHash;
fs.writeFileSync(path.join(root, 'contracts', 'TeaTraceHash.abi.json'), JSON.stringify(c.abi, null, 2));
fs.writeFileSync(path.join(root, 'contracts', 'TeaTraceHash.bin'), c.evm.bytecode.object);
fs.writeFileSync(path.join(root, 'contracts', 'TeaTraceHash.compiled.json'), JSON.stringify({
  contractName: 'TeaTraceHash',
  compiler: 'solc 0.8.20',
  abi: c.abi,
  bytecode: '0x' + c.evm.bytecode.object
}, null, 2));
console.log('编译成功: TeaTraceHash.abi.json, TeaTraceHash.bin, TeaTraceHash.compiled.json');
