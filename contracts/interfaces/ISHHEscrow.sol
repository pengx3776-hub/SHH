// SPDX-License-Identifier: MIT
pragma solidity ^0.8.24;

/// @notice Draft interface for testnet integration; not a deployable escrow.
/// @dev Order IDs encode UUID bytes in network byte order. Amounts are token
/// base units. Implementations must bind immutable order terms and enforce
/// authorization, deadlines, exact token receipt and single settlement.
interface ISHHEscrow {
    event OrderFunded(bytes16 indexed orderId, address indexed token, address indexed buyer, uint256 amount);
    event DeliveryConfirmed(bytes16 indexed orderId);
    event DisputeOpened(bytes16 indexed orderId, address indexed openedBy);
    event OrderSettled(bytes16 indexed orderId, uint256 buyerAmount, uint256 sellerAmount);

    /// @dev Implementations must verify authenticated order terms before funding.
    function fund(bytes16 orderId, address token, address seller, uint256 amount, uint64 deliveryDeadline, uint64 reviewPeriod, bytes calldata authorization) external;
    function markDelivered(bytes16 orderId) external;
    function release(bytes16 orderId) external;
    function refundExpired(bytes16 orderId) external;
    function openDispute(bytes16 orderId) external;
    /// @dev Restricted to authorized arbitration; allocations must sum to escrow.
    function resolveDispute(bytes16 orderId, uint256 buyerAmount, uint256 sellerAmount) external;
}
