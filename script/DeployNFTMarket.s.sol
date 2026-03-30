// SPDX-License-Identifier: MIT
pragma solidity ^0.8.0;

import {Script, console} from "forge-std/Script.sol";
import {NFTMarket} from "../src/NFTMarket.sol";
import {MyNFT} from "../src/MyNFT.sol";

contract DeployNFTMarket is Script {
    NFTMarket public nftMarket;
    MyNFT public myNFT;
    // uint256 public tokenId;

    function setUp() public {
        // myNFT = new MyNFT();

        // // 等待一下
        // vm.sleep(1000);
        // nftMarket = new NFTMarket(address(myNFT));

        // console.log("NFTMarket deployed at: ", address(nftMarket));
        // console.log("MyNFT deployed at: ", address(myNFT));
    }

    function run() public {
        vm.startBroadcast();
        // 授权NFT
        // myNFT.approve(address(nftMarket), tokenId);

        // uint256 _tokenId = uint(1);
        // uint256 _startingPrice = uint(1);
        // uint256 _duration = 600;
        // nftMarket.createAuction(_tokenId, _startingPrice, _duration);
        // setUp();

        myNFT = new MyNFT();

        // 等待一下
        vm.sleep(1000);
        nftMarket = new NFTMarket(address(myNFT));

        console.log("NFTMarket deployed at: ", address(nftMarket));
        console.log("MyNFT deployed at: ", address(myNFT));
        vm.stopBroadcast();
    }
}
