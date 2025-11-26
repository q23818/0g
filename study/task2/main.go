package main

import (
	"fmt"
	"os"
	//"github.com/0gfoundation/0g-storage-client/cmd"
)

func main() {
	//cmd.Execute()

	if len(os.Args) < 3 {
		panic("not enough arguments!")
	}
	privateKey := os.Args[1]
	filePath := os.Args[2]
	//filePath := "./tmp123456"

	fmt.Printf("uploadArgs: %#v\n", uploadArgs)
	evmRpc := "https://evmrpc-testnet.0g.ai/"
	updateTransactionFlags(&uploadArgs.transactionArgument, privateKey, evmRpc)

	indRpc := "https://indexer-storage-testnet-turbo.0g.ai"
	var fragmentSize int64 = 1024*1024*400
	updateUploadFlags(&uploadArgs, filePath, indRpc, fragmentSize)

	fmt.Printf("uploadArgs: %#v\n", uploadArgs)

	txHashes, rootHashes, _ := upload(nil, nil)
	fmt.Printf("txHashes: %#v\n", txHashes)

	outputPath := filePath + ".bak"

	roots := make([]string, len(rootHashes))
	for i, root := range rootHashes {
		roots[i] = root.String()
	}
	updateDownloadFlags(&downloadArgs, outputPath, indRpc, roots)
	fmt.Printf("downloadArgs: %#v\n", downloadArgs)
	download(nil, nil)
}

func updateTransactionFlags(args *transactionArgument, privateKey string, evmRpc string) {
	args.url = evmRpc// "Fullnode URL to interact with ZeroGStorage smart contract")
	args.key = privateKey// "Private key to interact with smart contract")
	//args.fee = 0// "fee paid in a0gi")
	//args.nonce = 0// "nonce of upload transaction")
}




//cmd.Flags().UintVar(&args.taskSize, "task-size", 10, "Number of segments to upload in single rpc request")

//upload必填flag：
//cmd.MarkFlagRequired("url")
//cmd.MarkFlagRequired("key")
//cmd.MarkFlagRequired("file")
//cmd.MarkFlagsOneRequired("indexer", "node") 声明一组互斥的标志（flags），要求用户必须至少提供其中一个标志的值，但不能同时提供所有标志
func updateUploadFlags(args *uploadArgument, filePath string, indRpc string, fragmentSize int64) {
	args.file = filePath// "File name to upload")
	//args.tags = "0x"// "Tags of the file")

	// 这两个二选一，互斥的flags
	//args.node = []string{}// "ZeroGStorage storage node URL")
	args.indexer = indRpc// "ZeroGStorage indexer URL")

	//args.expectedReplica = 1// "expected number of replications to upload")

	//args.skipTx = true// "Skip sending the transaction on chain if already exists")
	//args.finalityRequired = false// "Wait for file finality on nodes to upload")
	//args.taskSize = 10// "Number of segments to upload in single rpc request")

	args.fragmentSize = fragmentSize// "the size of fragment to split into when file is too large")

	//args.routines = runtime.GOMAXPROCS(0)// "number of go routines for uploading simutanously")
	//args.maxGasPrice = 0// "max gas price to send transaction")
	args.nRetries = 10// "number of retries for uploading when it's not gas price issue")
	//args.step = 15// "step of gas price increasing, step / 10 (for 15, the new gas price is 1.5 * last gas price)")
	//args.method = "min"// "method for selecting nodes, can be max, min, random, or positive number, if provided a number, will fail if the requirement cannot be met")
	//args.fullTrusted = true// "whether to use full trusted nodes")

	//args.timeout = 0// "cli task timeout, 0 for no timeout")
}

func updateDownloadFlags(args *downloadArgument, filePath, indexer string, roots []string ) {
	args.file = filePath // "file", "", "File name to download")
	//cmd.MarkFlagRequired("file")

	//args.nodes = []string{} // "ZeroGStorage storage node URL. Multiple nodes could be specified and separated by comma, e.g. url1,url2,url3")
	args.indexer = indexer // "ZeroGStorage indexer URL")
	//cmd.MarkFlagsOneRequired("indexer", "node") // 至少有一个

	//args.root = "" // "Merkle root to download file")
	args.roots = roots //[]string{}, "Merkle roots to download fragments")
	//cmd.MarkFlagsOneRequired("root", "roots") // 至少有一个
	//cmd.MarkFlagsMutuallyExclusive("root", "roots") //用于标记一组互斥的命令行标志

	//args.proof = false // "Whether to download with merkle proof for validation")

	//args.routines = runtime.GOMAXPROCS(0) // "number of go routines for downloading simultaneously")

	//args.timeout =  0 // "cli task timeout, 0 for no timeout")
}


/*
//[error] (from: https://docs.0g.ai/developer-hub/building-on-0g/storage/sdk)
func upload2(filePath string) {
	ctx := context.Background()
	if len(os.Args) < 2 {
		panic("not enough arguments!")
	}
	privateKey := os.Args[1]

	evmRpc := "https://evmrpc-testnet.0g.ai/"
	// Create Web3 client for blockchain interactions
	w3client := blockchain.MustNewWeb3(evmRpc, privateKey)
	defer w3client.Close()


	// create uploader

	// Create indexer client for node management
	indRpc := "https://indexer-storage-testnet-turbo.0g.ai"
	indexerClient, err := indexer.NewClient(indRpc)
	if err != nil {
	    fmt.Printf("failed to create indexer client:%v\n", err)
		return
	}
	defer indexerClient.Close()
	// evmRpc: 0G Chain RPC endpoint
	// 	Testnet: https://evmrpc-testnet.0g.ai/
	// 	Mainnet: https://evmrpc.0g.ai/
	// privateKey: Your Ethereum private key for signing transactions
	// indRpc: Indexer RPC endpoint
	// 	Testnet: https://indexer-storage-testnet-turbo.0g.ai
	// 	Mainnet: https://indexer-storage-turbo.0g.ai

	var expectedReplica uint = 1 //"expected number of replications to upload"
	var dropped []string = nil
	method := "min" // "method for selecting nodes, can be max, min, random, or positive number, if provided a number, will fail if the requirement cannot be met"
	fullTrusted := true // "whether to use full trusted nodes"

	// Select storage nodes before performing file operations:

	//[error] (from: https://docs.0g.ai/developer-hub/building-on-0g/storage/sdk)
	//nodes, err := indexerClient.SelectNodes(ctx, segNum, expectedReplicas, excludedNodes) // 这个是错误的,下面的ok的：
	//up, err := indexerClient.NewUploaderFromIndexerNodes(ctx, segNum, w3client, opt.ExpectedReplica, nil, opt.Method, opt.FullTrusted)
	nodes, err := indexerClient.SelectNodes(ctx, expectedReplica, dropped, method, fullTrusted) // dropped就是不需要这些节点！！！！！！！！！
	if err != nil {
		fmt.Printf("failed to select node:%v\n", err)
		return
	}
	//segNum: Identifies which storage segment to use
	//expectedReplicas: Number of file copies to maintain (minimum 1)
	//excludedNodes: List of nodes to exclude from selection

	// 这里很不完善，最好直接使用/cmd/upload.go
	// file upload
	// Create uploader
	uploader, err := transfer.NewUploader(ctx, w3client, nodes)
	if err != nil {
	    fmt.Printf("failed to create uploader:%v\n", err)
		return
	}

	// Upload file
	txnHash, rootHash, err := uploader.UploadFile(ctx, filePath)
	if err != nil {
		// Handle error
	}
	fmt.Printf("txnHash: %s\n",  txnHash.String())
	fmt.Printf("File hash: %s\n", rootHash.String())

	//Calculate a file's Merkle root hash for identification:
	//rootHash, err := core.MerkleRoot(filePath)
	//if err != nil {
	//    // Handle error
	//}
	//fmt.Printf("File hash: %s\n", rootHash.String())

	//return nodes, txnHash
}


//Parameters:
//	ctx: Context for download operation
//	rootHash: File's unique identifier (Merkle root hash)
//	outputPath: Where to save the downloaded file
//	withProof: Enable/disable Merkle proof verification (true/false)
func download2(nodes []*node.ZgsClient, rootHash, outputPath, indRpc string, withProof bool) error {
	ctx := context.Background()
	// Create downloader
	downloader, err := transfer.NewDownloader(nodes)
	if err != nil {
		fmt.Printf("failed to create downloader: %#v\n", err)
		return err
	}

	// Download with optional verification
	err = downloader.Download(ctx, rootHash, outputPath, withProof)
	//func (downloader *Downloader) Download(ctx context.Context, root, filename string, withProof bool) error {
	if err != nil {
		fmt.Printf("failed to download:%#v\n", err)
		return err
	}

	return nil
}
*/
