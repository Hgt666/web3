// SPDX-License-Identifier: MIT
pragma solidity ^0.8.17;

contract Store {
    uint256 private value;

    function set(uint256 _value) public {
        value = _value;
    }

    function get() public view returns (uint256) {
        return value;
    }

    function increment() public {
        value += 1;
    }


}