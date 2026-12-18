// SPDX-License-Identifier: MIT
pragma solidity ^0.8.24;
import "../src/TestnetEscrow.sol";
import "../src/MockUSDT.sol";
interface Vm {
 function addr(uint256) external returns(address);
 function sign(uint256,bytes32) external returns(uint8,bytes32,bytes32);
 function prank(address) external;
 function warp(uint256) external;
 function expectRevert() external;
}
contract TestnetEscrowTest {
 Vm constant vm=Vm(address(uint160(uint256(keccak256("hevm cheat code")))));
 MockUSDT token;
 TestnetEscrow escrow;
 address buyer=address(0xB1);
 address seller=address(0x51);
 address arbiter=address(0xA1);
 bytes16 constant ID=bytes16(uint128(1));
 uint256 constant AMOUNT=100_000_000;
 uint64 deadline;
 uint64 constant REVIEW=3600;
 function setUp() public {
 token=new MockUSDT();
 escrow=new TestnetEscrow(address(token),arbiter,vm.addr(123));
 token.mint(buyer,AMOUNT);
 vm.prank(buyer); token.approve(address(escrow),AMOUNT);
 deadline=uint64(block.timestamp+3600);
 }
 function signature(uint256 key) internal returns(bytes memory) {
 bytes32 d=keccak256(abi.encode(block.chainid,address(escrow),ID,address(token),buyer,seller,AMOUNT,deadline,REVIEW));
 (uint8 v,bytes32 r,bytes32 s)=vm.sign(key,keccak256(abi.encodePacked("\x19Ethereum Signed Message:\n32",d)));
 return abi.encodePacked(r,s,v);
 }
 function fund() internal {
 bytes memory sig=signature(123);
 vm.prank(buyer); escrow.fund(ID,address(token),seller,AMOUNT,deadline,REVIEW,sig);
 require(token.balanceOf(address(escrow))==AMOUNT,"escrow balance");
 }
 function deliver() internal { vm.prank(seller); escrow.markDelivered(ID); }
 function testReleaseAndNoDoubleSettlement() public {
 fund(); deliver(); vm.prank(buyer); escrow.release(ID);
 require(token.balanceOf(seller)==AMOUNT && token.balanceOf(address(escrow))==0,"release");
 vm.expectRevert(); vm.prank(buyer); escrow.release(ID);
 }
 function testExpiredRefund() public {
 fund(); vm.warp(deadline); escrow.refundExpired(ID);
 require(token.balanceOf(buyer)==AMOUNT && token.balanceOf(address(escrow))==0,"refund");
 }
 function testReviewTimeoutRelease() public {
 fund(); deliver(); vm.warp(block.timestamp+REVIEW); escrow.release(ID);
 require(token.balanceOf(seller)==AMOUNT,"timeout");
 }
 function testArbitration() public {
 fund(); vm.prank(buyer); escrow.openDispute(ID);
 vm.expectRevert(); vm.prank(seller); escrow.resolveDispute(ID,AMOUNT,0);
 vm.prank(arbiter); escrow.resolveDispute(ID,AMOUNT/4,AMOUNT-AMOUNT/4);
 require(token.balanceOf(buyer)==AMOUNT/4 && token.balanceOf(seller)==AMOUNT-AMOUNT/4 && token.balanceOf(address(escrow))==0,"split");
 }
 function testInvalidAuthorization() public {
 bytes memory sig=signature(124);
 vm.expectRevert(); vm.prank(buyer); escrow.fund(ID,address(token),seller,AMOUNT,deadline,REVIEW,sig);
 require(token.balanceOf(buyer)==AMOUNT,"balance");
 }
 function testUnauthorizedDelivery() public {
 fund(); vm.expectRevert(); vm.prank(buyer); escrow.markDelivered(ID);
 }
 function testEarlyRefundRejected() public {
 fund(); vm.expectRevert(); escrow.refundExpired(ID);
 }
}
