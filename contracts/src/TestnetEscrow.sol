// SPDX-License-Identifier: MIT
pragma solidity ^0.8.24;
import "../interfaces/ISHHEscrow.sol";
interface ITestToken {
 function balanceOf(address) external view returns(uint256);
 function transfer(address,uint256) external returns(bool);
 function transferFrom(address,address,uint256) external returns(bool);
}
/// @notice Testnet prototype only. Not audited or suitable for real funds.
contract TestnetEscrow is ISHHEscrow {
 enum State { None, Funded, Delivered, Disputed, Settled }
 struct Order { address buyer; address seller; uint256 amount; uint64 deadline; uint64 review; uint256 deliveredAt; State state; }
 mapping(bytes16 => Order) public orders;
 address public immutable token;
 address public immutable arbiter;
 address public immutable authorizer;
 bool private locked;
 modifier guard() { require(!locked,"reentry"); locked=true; _; locked=false; }
 constructor(address t,address a,address s) {
 require(block.chainid==97 || block.chainid==31337,"test chain only");
 require(t.code.length>0 && a!=address(0) && s!=address(0),"config");
 token=t; arbiter=a; authorizer=s;
 }
 function fund(bytes16 id,address t,address seller,uint256 amount,uint64 deadline,uint64 review,bytes calldata auth) external override guard {
 require(id!=bytes16(0) && orders[id].state==State.None && t==token && seller!=address(0) && seller!=msg.sender && amount>0 && deadline>block.timestamp && review>0,"terms");
 bytes32 digest=keccak256(abi.encode(block.chainid,address(this),id,t,msg.sender,seller,amount,deadline,review));
 require(auth.length==65,"signature");
 bytes32 r; bytes32 s; uint8 v;
 assembly { r := calldataload(auth.offset) s := calldataload(add(auth.offset,32)) v := byte(0,calldataload(add(auth.offset,64))) }
 require(uint256(s)<=0x7fffffffffffffffffffffffffffffff5d576e7357a4501ddfe92f46681b20a0 && (v==27 || v==28),"signature");
 require(ecrecover(keccak256(abi.encodePacked("\x19Ethereum Signed Message:\n32",digest)),v,r,s)==authorizer,"unauthorized");
 orders[id]=Order(msg.sender,seller,amount,deadline,review,0,State.Funded);
 uint256 beforeBalance=ITestToken(token).balanceOf(address(this));
 require(ITestToken(token).transferFrom(msg.sender,address(this),amount),"transfer");
 require(ITestToken(token).balanceOf(address(this))==beforeBalance+amount,"receipt");
 emit OrderFunded(id,t,msg.sender,amount);
 }
 function markDelivered(bytes16 id) external override guard {
 Order storage o=orders[id]; require(o.state==State.Funded && msg.sender==o.seller && block.timestamp<o.deadline,"delivery");
 o.state=State.Delivered; o.deliveredAt=block.timestamp; emit DeliveryConfirmed(id);
 }
 function release(bytes16 id) external override guard {
 Order storage o=orders[id]; require(o.state==State.Delivered && (msg.sender==o.buyer || block.timestamp>=o.deliveredAt+o.review),"release");
 settle(id,o,0,o.amount);
 }
 function refundExpired(bytes16 id) external override guard {
 Order storage o=orders[id]; require(o.state==State.Funded && block.timestamp>=o.deadline,"refund"); settle(id,o,o.amount,0);
 }
 function openDispute(bytes16 id) external override guard {
 Order storage o=orders[id]; require((msg.sender==o.buyer || msg.sender==o.seller) && ((o.state==State.Funded && block.timestamp<o.deadline) || (o.state==State.Delivered && block.timestamp<o.deliveredAt+o.review)),"dispute");
 o.state=State.Disputed; emit DisputeOpened(id,msg.sender);
 }
 function resolveDispute(bytes16 id,uint256 b,uint256 s) external override guard {
 Order storage o=orders[id]; require(msg.sender==arbiter && o.state==State.Disputed && b+s==o.amount,"arbitration"); settle(id,o,b,s);
 }
 function settle(bytes16 id,Order storage o,uint256 b,uint256 s) private {
 o.state=State.Settled;
 if(b>0) require(ITestToken(token).transfer(o.buyer,b),"buyer transfer");
 if(s>0) require(ITestToken(token).transfer(o.seller,s),"seller transfer");
 emit OrderSettled(id,b,s);
 }
}
