// SPDX-License-Identifier: MIT
pragma solidity ^0.8.0;


import {Script} from    "forge-std/Script.sol";
import {Store} from    "../src/Store.sol";

contract StoreDeploy is Script {
    function run( ) public {
        vm.startBroadcast();
        Store store = new Store();

        vm.stopBroadcast();
    }
}