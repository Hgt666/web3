// SPDX-License-Identifier: MIT
pragma solidity ^0.8.0;

import {IERC721} from "@openzeppelin/contracts/token/ERC721/IERC721.sol";
import {Ownable} from "@openzeppelin/contracts/access/Ownable.sol";
// import {IERC20} from "@openzeppelin/contracts/token/ERC20/IERC20.sol";
import {ReentrancyGuard} from "@openzeppelin/contracts/utils/ReentrancyGuard.sol";

contract NFTMarket is Ownable,ReentrancyGuard {
    // 拍卖NFT结构体
    struct Auction {
        address seller; // 卖家地址
        uint256 tokenId; // NFT代币ID
        uint256 startingPrice; // 起始价格
        uint duration; // 拍卖持续时间
        bool isActive; // 是否正在进行拍卖
        address highestBidder; // 最高出价者地址
        uint256 highestBid; // 最高出价
        uint endTime; // 拍卖结束时间
    }

    // 用户创建的拍卖列表
    mapping(address => mapping(uint256 => Auction)) public userAuctions;

    // 拍卖Id=>拍卖
    mapping(uint256 => Auction) public auctions;

    // 拍卖列表
    Auction[] public auctionsList;

    // 上一个出价者待退款金额
    mapping(address => uint256) public pendingRefunds;

    // 拍卖ID
    uint public nextAuctionId;
    
    // 出价记录
    mapping(uint256 => mapping(address => uint256)) public bidRecords;

    // 出价记录结构体
    struct BidRecord {
        address bidder; // 出价者地址
        uint256 amount; // 出价金额
    }

    // 出价记录列表
    mapping(uint256 => BidRecord[]) public bidRecordList;

    IERC721 public nftContract; // NFT合约

    constructor(address _nftContract) Ownable(msg.sender) {
        nftContract = IERC721(_nftContract);
    }

    // 事件定义
    // 创建拍卖事件
    event AuctionCreated(
        uint256 indexed auctionId,
        address indexed seller,
        uint256 indexed tokenId,
        uint256 startingPrice,
        uint duration
    );

    // 出价事件
    event AuctionBid(uint256 indexed auctionId, address indexed bidder, uint256 amount);

    // 结束拍卖事件
    event AuctionEnded(uint256 indexed auctionId, address indexed winner, uint256 amount);

    /**
     * @dev 创建拍卖
     * @param _tokenId NFT代币ID
     * @param _startingPrice 起始价格
     * @param _duration 拍卖持续时间(1-90天)
     */
    function createAuction(
        uint256 _tokenId,
        uint256 _startingPrice,
        uint _duration
    ) public returns(uint) {
        // 校验NFT是否存在及NFT是否属于卖家
        require(
            nftContract.ownerOf(_tokenId) == msg.sender,
            "this nft is not of you"
        );
        // 校验起始价格是否大于0
        require(_startingPrice > 0.01 ether, "_startingPrice must be greater than 0.01 ether");
        // 校验持续时间是否大于0
        require(
            _duration >= 1 && _duration <= 9000,
            "_duration must be greater than 1 "
        );
        // 向合约转入NFT
        // nftContract.safeTransferFrom(msg.sender, address(this), _tokenId);
        // 创建拍卖
        Auction memory auction = Auction({
            seller: msg.sender,
            tokenId: _tokenId,
            startingPrice: _startingPrice * 0.01 ether, // 10
            duration: _duration * 1 seconds,
            isActive: true,
            highestBidder: address(0),
            highestBid: 0,
            endTime: block.timestamp + (_duration * 1 seconds)
        });
        nextAuctionId++;
        auctions[nextAuctionId] = auction;
        
        userAuctions[msg.sender][nextAuctionId] = auction;
        // 加入拍卖列表
        auctionsList.push(auction);

        // 触发创建拍卖事件
        emit AuctionCreated(
            nextAuctionId - 1,
            msg.sender,
            _tokenId,
            _startingPrice,
            _duration * 1 seconds
        );
        return nextAuctionId ;
    }

    /**
     * @dev 出价
     * @param _auctionId 拍卖ID
    
    */
    function bid(uint256 _auctionId) public payable {
        // 创建拍卖的人不能出价
        require(
            userAuctions[msg.sender][_auctionId].seller != msg.sender,
            "you can not bid"
        );
        // 校验拍卖是否存在
        require(auctions[_auctionId].isActive, "auction not exist");
        // 检查是否在拍卖时间内
        require(
            block.timestamp < auctions[_auctionId].endTime,
            "auction time is over"
        );
        // 如果有人出价，则出价金额必须大于等于当前最高出价
        require(
            msg.value > auctions[_auctionId].highestBid,
            "The current bid must be higher than the highest price."
        );
        // 如果有最高价，则记录出价者的地址和出价金额
        if (auctions[_auctionId].highestBid > 0) {
            pendingRefunds[auctions[_auctionId].highestBidder];
        }

        // 出价
        auctions[_auctionId].highestBidder = msg.sender;
        auctions[_auctionId].highestBid = msg.value;

        // 记录出价记录
        bidRecords[_auctionId][msg.sender] = msg.value;

        // 记录出价记录列表
        BidRecord memory bidRecord = BidRecord({
            bidder: msg.sender,
            amount: msg.value
        });
        bidRecordList[_auctionId].push(bidRecord);        
        // 触发出价事件
        emit AuctionBid(_auctionId, msg.sender, msg.value);
    }

    /**
     * @dev 结束拍卖
     * @param _auctionId 拍卖ID
     */

    function endAuction(uint256 _auctionId) public {
        // 校验拍卖是否激活
        require(auctions[_auctionId].isActive, "auction not exist");
        // 校验拍卖是否结束
        require(
            block.timestamp > auctions[_auctionId].endTime,
            "The auction is not yet at its end time."
        );

        // 必须是卖家才能结束拍卖
        require(
            msg.sender == auctions[_auctionId].seller,
            "only seller can end auction"
        );

        // 结束拍卖
        uint256 tokenId = auctions[_auctionId].tokenId;
        uint256 amount = auctions[_auctionId].highestBid;
        address winner = auctions[_auctionId].highestBidder;
        auctions[_auctionId].isActive = false;
        
        // 当前NFT拥有者
        // address currentNFTOwner = nftContract.ownerOf(tokenId);
        // require(currentNFTOwner==address(this),"currentNFTOwner not equal to msg.sender");

        // 把NFT转给最高出价者，需要先验证合约是否已授权
        require(
            nftContract.getApproved(tokenId) == address(this) ||
                nftContract.isApprovedForAll(msg.sender, address(this)),
            "contract not authorized"
        );

        // 转移NFT给最高价
        nftContract.safeTransferFrom(msg.sender, winner, tokenId);

        

        // 把钱转给卖家
        // IERC20(address(this)).transfer(
        //     address(auctions[_auctionId].seller),
        //     address(this).balance
        // );
        (bool success, )= payable(address(auctions[_auctionId].seller)).call{value: amount}("");
        require(success, "transfer failed");


        // 触发结束拍卖事件
        emit AuctionEnded(_auctionId, winner, amount);
    }


    // 通过拍卖ID获取拍卖信息
    function getAuctions(uint _auctionId) public view returns (Auction memory) {
        return auctions[_auctionId];
    
    }

    // 实现onERC721Received方法，接收NFT
    function onERC721Received(
        address,
        address,
        uint256,
        bytes memory
    ) public virtual returns (bytes4) {
        return this.onERC721Received.selector;
    }


    // 退款
    function withdraw() public nonReentrant {
        // 校验是否有待退款金额
        require(pendingRefunds[msg.sender]>0,"no balance can refund");
        // 退款
        uint256 amount = pendingRefunds[msg.sender];
        // CEI+可重入锁
        pendingRefunds[msg.sender] = 0;
        // 转账
        (bool success, )= payable(msg.sender).call{value: amount}("");
        require(success, "transfer failed");

    }

    receive() external payable {}

    fallback() external payable {}
}
