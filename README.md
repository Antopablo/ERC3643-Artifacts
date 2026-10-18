- npm install --save-dev hardhat@2.17.0
- npm install @erc3643org/erc-3643 
- npm install @onchain-id/solidity-solidity 
- npm install @tokeny/t-rex (only for compliances modules)
- npm install @openzeppelin/hardhat-upgrades
- npm install @openzeppelin/contracts@^4.9.6
- npm install @openzeppelin/contracts-upgradeable@^4.9.6
- npm install hardhat-dependency-compiler
- npm install hardhat-contract-sizer
- npx hardhat compile
- npm install --save-dev hardhat-dependency-compiler
- npx ts-node scripts/exportArtifacts.ts

## How to use

- Reference the path of you .sol file in hardhat.config.js
- npx hardhat compile
- node scripts/exportArtifacts.js
- node scripts/generateAbiGen.js