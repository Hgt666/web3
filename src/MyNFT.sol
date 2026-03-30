// SPDX-License-Identifier: MIT
pragma solidity ^0.8.0;

import {ERC721} from "@openzeppelin/contracts/token/ERC721/ERC721.sol";
import {
    ERC721URIStorage
} from "@openzeppelin/contracts/token/ERC721/extensions/ERC721URIStorage.sol";
import {Ownable} from "@openzeppelin/contracts/access/Ownable.sol";
import {
    IERC721Receiver
} from "@openzeppelin/contracts/token/ERC721/IERC721Receiver.sol";

contract MyNFT is ERC721, ERC721URIStorage, Ownable {
    // 已发行的NFT数量
    uint256 public totalSupply;

    // tokenId 计数
    uint public tokenIdCounter;

    // 最大发行数量
    uint256 public constant MAX_SUPPLY = 10000;

    // 铸造NFT价格
    uint256 public constant MINT_PRICE=0.01 ether;

    constructor() ERC721("MyNFT", "MNFT") Ownable(msg.sender) {}

    // 定义事件
    event Mint(address indexed to, uint256 indexed tokenId, string tokenURI);

    // 铸造NFT
    function mint(string memory _tokenURi) public payable onlyOwner returns(uint256) {
        // 检查铸造数量是否超过限制
        require(totalSupply < MAX_SUPPLY, "NFT mint is rather MAX_SUPPLY");
        // 检查铸造价格是否足够
        require(msg.value >= MINT_PRICE, "NFT mint price is rather MINT_PRICE");

        // 铸造NFT
        tokenIdCounter++;
        _safeMint(msg.sender, tokenIdCounter);
        _setTokenURI(tokenIdCounter, _tokenURi);
        // 增加铸造数量
        totalSupply = tokenIdCounter;

        // 触发事件
        emit Mint(msg.sender, tokenIdCounter, _tokenURi);
        return tokenIdCounter;
    }

    function supportsInterface(
        bytes4 interfaceId
    ) public view override(ERC721, ERC721URIStorage) returns (bool) {
        return super.supportsInterface(interfaceId);
    }

    function tokenURI(
        uint tokenId
    ) public view override(ERC721, ERC721URIStorage) returns (string memory) {
        return super.tokenURI(tokenId);
    }

    // 实现onERC721Received方法
    function onERC721Received(
        address,
        address,
        uint256,
        bytes memory
    ) public virtual returns (bytes4) {
        return bytes4(keccak256("onERC721Received(address,address,uint256,bytes)"));
    }

    receive() external payable {}

    fallback() external payable {}
}
