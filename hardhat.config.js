require("@nomicfoundation/hardhat-toolbox");
require("@nomicfoundation/hardhat-toolbox");
require('@openzeppelin/hardhat-upgrades');
require("hardhat-dependency-compiler");
require("@nomicfoundation/hardhat-verify");
require("hardhat-contract-sizer");


module.exports = {
  solidity: {
    compilers: [
      {
        version: "0.8.17",
        settings: {
          optimizer: {
            enabled: true,
            runs: 1000,
          },
        },
      },
      {
        version: "0.8.20",
        settings: {
          optimizer: {
            enabled: true,
            runs: 1000,
          },
        },
      }
    ],
  },
  contractSizer: {
    alphaSort: true,
    disambiguatePaths: false,
    runOnCompile: true,
    strict: true,
  },
  dependencyCompiler: {
    paths: [
      '@erc3643org/erc-3643/contracts/registry/implementation/ClaimTopicsRegistry.sol',
      '@erc3643org/erc-3643/contracts/registry/implementation/TrustedIssuersRegistry.sol',
      '@erc3643org/erc-3643/contracts/registry/implementation/IdentityRegistryStorage.sol',
      '@erc3643org/erc-3643/contracts/registry/implementation/IdentityRegistry.sol',
      '@erc3643org/erc-3643/contracts/compliance/modular/ModularCompliance.sol',
      '@tokenysolutions/t-rex/contracts/compliance/modular/modules/TransferRestrictModule.sol',
      '@tokenysolutions/t-rex/contracts/compliance/modular/modules/MaxBalanceModule.sol',
      '@tokenysolutions/t-rex/contracts/compliance/modular/modules/SupplyLimitModule.sol',
      '@erc3643org/erc-3643/contracts/token/Token.sol',
      '@erc3643org/erc-3643/contracts/factory/TREXFactory.sol',
      '@erc3643org/erc-3643/contracts/proxy/TokenProxy.sol',
      '@erc3643org/erc-3643/contracts/proxy/IdentityRegistryProxy.sol',
      '@erc3643org/erc-3643/contracts/proxy/authority/TREXImplementationAuthority.sol',
      '@erc3643org/erc-3643/contracts/compliance/legacy/DefaultCompliance.sol',
      '@onchain-id/solidity/contracts/Identity.sol',
      '@onchain-id/solidity/contracts/ClaimIssuer.sol',
      '@onchain-id/solidity/contracts/proxy/IdentityProxy.sol',
      '@onchain-id/solidity/contracts/proxy/ImplementationAuthority.sol',
      '@onchain-id/solidity/contracts/factory/IdFactory.sol'
    ]
  }
};