// SPDX-License-Identifier: MIT
pragma solidity ^0.8.20;

/// @notice Vincula identityHash e carteira globalmente no consórcio.
contract IdentityRegistry {
    uint8 public constant ROLE_PASSENGER = 1;
    uint8 public constant ROLE_DRIVER = 2;

    struct Identity {
        bytes32 identityHash;
        address wallet;
        string companyId;
        uint8 role;
        uint256 registeredAt;
        bool active;
    }

    mapping(address => Identity) private identities;
    mapping(bytes32 => address) private hashToWallet;

    event IdentityRegistered(
        address indexed wallet,
        bytes32 indexed identityHash,
        string companyId,
        uint8 role,
        uint256 timestamp
    );
    event CompanyUpdated(address indexed wallet, string newCompanyId, uint256 timestamp);

    function register(bytes32 identityHash, string calldata companyId, uint8 role) external {
        require(identityHash != bytes32(0), "Invalid identityHash");
        require(bytes(companyId).length > 0, "Company required");
        require(role == ROLE_PASSENGER || role == ROLE_DRIVER, "Invalid role");
        require(!identities[msg.sender].active, "Wallet already registered");
        require(hashToWallet[identityHash] == address(0), "Identity already registered");

        identities[msg.sender] = Identity({
            identityHash: identityHash,
            wallet: msg.sender,
            companyId: companyId,
            role: role,
            registeredAt: block.timestamp,
            active: true
        });
        hashToWallet[identityHash] = msg.sender;

        emit IdentityRegistered(msg.sender, identityHash, companyId, role, block.timestamp);
    }

    function updateCompany(string calldata newCompanyId) external {
        require(identities[msg.sender].active, "Wallet not registered");
        require(bytes(newCompanyId).length > 0, "Company required");

        identities[msg.sender].companyId = newCompanyId;
        emit CompanyUpdated(msg.sender, newCompanyId, block.timestamp);
    }

    function getIdentity(address wallet) external view returns (Identity memory) {
        return identities[wallet];
    }

    function resolveWallet(bytes32 identityHash) external view returns (address) {
        return hashToWallet[identityHash];
    }

    function isRegistered(address wallet) external view returns (bool) {
        return identities[wallet].active;
    }
}
