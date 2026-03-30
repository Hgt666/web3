package config


type Config struct {

	RpcURL string
	NFTContractAddr string
	NFTMarketContract string
	PrivateKeyHex string
	WsURL string
}

func GetConfig() *Config {
	return &Config{
		RpcURL: "http://localhost:8545",
		NFTContractAddr: "0x5FbDB2315678afecb367f032d93F642f64180aa3",
		NFTMarketContract: "0xe7f1725E7734CE288F8367e1Bb143E90bb3F0512",
		PrivateKeyHex: "ac0974bec39a17e36ba4a6b4d238ff944bacb478cbed5efcae784d7bf4f2ff80",
		WsURL: "ws://localhost:8545",
	}
}