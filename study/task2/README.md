uploadArgs: main.uploadArgument{transactionArgument:main.transactionArgument{url:"", key:"", fee:0, nonce:0x0}, file:"", tags:"0x", node:[]string{}, indexer:"", expectedReplica:0x1, skipTx:true, finalityRequired:false, taskSize:0xa, routines:10, fragmentSize:4294967296, maxGasPrice:0x0, nRetries:0, step:15, method:"min", fullTrusted:true, timeout:0}

uploadArgs: main.uploadArgument{transactionArgument:main.transactionArgument{url:"https://evmrpc-testnet.0g.ai/", key:"0x3df5780379d6f985af2fa99b6aa0dc6652a012f9de2c31b7a05121588eab6848", fee:0, nonce:0x0}, file:"/Users/liu/2025/dev/web3/0g/0gfoundation/0g-storage-client-main/tmp123456", tags:"0x", node:[]string{}, indexer:"https://indexer-storage-testnet-turbo.0g.ai", expectedReplica:0x1, skipTx:true, finalityRequired:false, taskSize:0xa, routines:10, fragmentSize:419430400, maxGasPrice:0x0, nRetries:10, step:15, method:"min", fullTrusted:true, timeout:0}

INFO[0012] get storage nodes from indexer (trusted: 2, discovered: 0) 
INFO[0014] fragment size: 536870912                     
INFO[0014] splitted origin file into 8 fragments, 536870912 bytes each. 
INFO[0014] batch submitting fragments 0 to 8...         
INFO[0014] Prepare to upload batchly                     dataNum=8
INFO[0014] Data prepared to upload                       chunks=2097152 segments=2048 size=536870912
INFO[0014] Data merkle root calculated                   root=0x128424794acfc7a2bd4528dddf9a90a459a285104bb6d1a3d47948f83bf93855
INFO[0015] Data prepared to upload                       chunks=2097152 segments=2048 size=536870912
INFO[0015] Data merkle root calculated                   root=0x7fb1861c77c9f27f0baf8abbd34985ccf5784b9dbf388efbafb0d4de795d2907
INFO[0016] Data prepared to upload                       chunks=2097152 segments=2048 size=536870912
INFO[0016] Data merkle root calculated                   root=0x9e60c0e1b2d148b5739b4e494db4d283295f779012b6e5cd86b696c70fbca1b0
INFO[0017] Data prepared to upload                       chunks=2097152 segments=2048 size=536870912
INFO[0017] Data merkle root calculated                   root=0xc2d8aee59fba0e2309e6495a5f2a08580e1e490012f492cbc870b849fadf23e2
INFO[0018] Data prepared to upload                       chunks=2097152 segments=2048 size=536870912
INFO[0018] Data merkle root calculated                   root=0x5cdf33d9ed98ab726e7096311f8b9831d215231d3d4a4aa8b158751c0d40ec3c
INFO[0019] Data prepared to upload                       chunks=2097152 segments=2048 size=536870912
INFO[0019] Data merkle root calculated                   root=0xfccbba152695a15d581d64b6774a132f917144ca967947cdd8f2dd59fb47ccc8
INFO[0020] Data prepared to upload                       chunks=2097152 segments=2048 size=536870912
INFO[0020] Data merkle root calculated                   root=0x330642609127d7bf2e1d52941a397e1ac95cb26e4ed67a5cacc9117924ded270
INFO[0020] Data prepared to upload                       chunks=2097152 segments=2048 size=536870912
INFO[0021] Data merkle root calculated                   root=0xe555b9487b9f08d147094069f0d677769ac6da984e3378474bc776c6b8293f6b
INFO[0026] batch submit with fee                         fee(neuron)=515624999994785792
INFO[0026] Set nonce                                     nonce=0
INFO[0026] Set gas price                                 gasPrice=4000000007
INFO[0028] Transaction receipt                           receipt="<nil>" txHash=0x4f513f277a4b627313ee7d5b63d82212bbde6e7ef0cd8b625619ab10eec98208
INFO[0031] Transaction receipt                           receipt="<nil>" txHash=0x4f513f277a4b627313ee7d5b63d82212bbde6e7ef0cd8b625619ab10eec98208
INFO[0034] Transaction receipt                           receipt="&{0x4909b2813bb159864cca760bc00f9fb94449aca8d3390b2dd8c308b9f52a0ce3 8046247 <nil> <nil> 864497 4000000007 0xa139284dc302Ce7Cd41bf19A=
INFO[0037] Succeeded to send transaction to append log entry  hash=0x4f513f277a4b627313ee7d5b63d82212bbde6e7ef0cd8b625619ab10eec98208
INFO[0037] Wait for log entry on storage node            finality=1 root=0xe555b9487b9f08d147094069f0d677769ac6da984e3378474bc776c6b8293f6b txSeq=9754
INFO[0039] Wait for log entry on storage node            finality=1 root=0x128424794acfc7a2bd4528dddf9a90a459a285104bb6d1a3d47948f83bf93855 txSeq=9747
INFO[0041] Begin to upload file                          nodeNum=2 root=0x128424794acfc7a2bd4528dddf9a90a459a285104bb6d1a3d47948f83bf93855 segNum=2048 sequence=9747
INFO[0174] Completed to upload file                      duration=2m13.231042166s root=0x128424794acfc7a2bd4528dddf9a90a459a285104bb6d1a3d47948f83bf93855 segNum=2048 sequence=9747
INFO[0174] Wait for log entry on storage node            finality=1 root=0x128424794acfc7a2bd4528dddf9a90a459a285104bb6d1a3d47948f83bf93855 txSeq=9747
INFO[0175] Wait for log entry on storage node            finality=1 root=0x7fb1861c77c9f27f0baf8abbd34985ccf5784b9dbf388efbafb0d4de795d2907 txSeq=9748
INFO[0177] Begin to upload file                          nodeNum=2 root=0x7fb1861c77c9f27f0baf8abbd34985ccf5784b9dbf388efbafb0d4de795d2907 segNum=2048 sequence=9748
ERRO[0213] Failed to upload segmentsfailed after 0 retries: Node: http://34.169.28.106:5678, Method: zgs_uploadSegmentsByTxSeq, Message: timeout  numSegments=2048 segIndex=161 startSegIdx=141 taskId=1
ERRO[0214] Failed to upload segmentsfailed after 0 retries: Node: http://34.169.28.106:5678, Method: zgs_uploadSegmentsByTxSeq, Message: context canceled  numSegments=2048 segIndex=581 startSegIdx=56=
ERRO[0214] Failed to upload segmentsfailed after 0 retries: Node: http://34.169.28.106:5678, Method: zgs_uploadSegmentsByTxSeq, Message: context canceled  numSegments=2048 segIndex=601 startSegIdx=58=
ERRO[0219] Failed to upload segmentsfailed after 0 retries: Node: http://34.169.28.106:5678, Method: zgs_uploadSegmentsByTxSeq, Message: context canceled  numSegments=2048 segIndex=641 startSegIdx=62=
ERRO[0225] Failed to upload segmentsfailed after 0 retries: Node: http://34.169.28.106:5678, Method: zgs_uploadSegmentsByTxSeq, Message: context canceled  numSegments=2048 segIndex=561 startSegIdx=54=
FATA[0225] Failed to upload file with full trusted nodes  error="Failed to upload file: Trusted nodes upload error: Failed to upload segment: failed after 0 retries: Node: http://34.169.28.106:5678, M
liu@air task2 % 


INFO[0008] get storage nodes from indexer (trusted: 2, discovered: 0)
INFO[0010] fragment size: 536870912
INFO[0010] splitted origin file into 8 fragments, 536870912 bytes each.
INFO[0010] batch submitting fragments 0 to 8...
INFO[0010] Prepare to upload batchly                     dataNum=8
INFO[0010] Data prepared to upload                       chunks=2097152 segments=2048 size=536870912
INFO[0011] Data merkle root calculated                   root=0x128424794acfc7a2bd4528dddf9a90a459a285104bb6d1a3d47948f83bf93855
INFO[0011] Data prepared to upload                       chunks=2097152 segments=2048 size=536870912
INFO[0012] Data merkle root calculated                   root=0x7fb1861c77c9f27f0baf8abbd34985ccf5784b9dbf388efbafb0d4de795d2907
INFO[0012] Data prepared to upload                       chunks=2097152 segments=2048 size=536870912
INFO[0012] Data merkle root calculated                   root=0x9e60c0e1b2d148b5739b4e494db4d283295f779012b6e5cd86b696c70fbca1b0
INFO[0012] Data prepared to upload                       chunks=2097152 segments=2048 size=536870912
INFO[0013] Data merkle root calculated                   root=0xc2d8aee59fba0e2309e6495a5f2a08580e1e490012f492cbc870b849fadf23e2
INFO[0013] Data prepared to upload                       chunks=2097152 segments=2048 size=536870912
INFO[0013] Data merkle root calculated                   root=0x5cdf33d9ed98ab726e7096311f8b9831d215231d3d4a4aa8b158751c0d40ec3c
INFO[0014] Data prepared to upload                       chunks=2097152 segments=2048 size=536870912
INFO[0014] Data merkle root calculated                   root=0xfccbba152695a15d581d64b6774a132f917144ca967947cdd8f2dd59fb47ccc8
INFO[0014] Data prepared to upload                       chunks=2097152 segments=2048 size=536870912
INFO[0015] Data merkle root calculated                   root=0x330642609127d7bf2e1d52941a397e1ac95cb26e4ed67a5cacc9117924ded270
INFO[0015] Data prepared to upload                       chunks=2097152 segments=2048 size=536870912
INFO[0015] Data merkle root calculated                   root=0xe555b9487b9f08d147094069f0d677769ac6da984e3378474bc776c6b8293f6b
INFO[0015] Begin to upload file                          nodeNum=2 root=0x128424794acfc7a2bd4528dddf9a90a459a285104bb6d1a3d47948f83bf93855 segNum=2048 sequence=9747
INFO[0016] Completed to upload file                      duration=897.754584ms root=0x128424794acfc7a2bd4528dddf9a90a459a285104bb6d1a3d47948f83bf93855 segNum=2048 sequence=9747
INFO[0016] Wait for log entry on storage node            finality=1 root=0x128424794acfc7a2bd4528dddf9a90a459a285104bb6d1a3d47948f83bf93855 txSeq=9747
INFO[0018] Begin to upload file                          nodeNum=2 root=0x7fb1861c77c9f27f0baf8abbd34985ccf5784b9dbf388efbafb0d4de795d2907 segNum=2048 sequence=9748
INFO[0086] Completed to upload file                      duration=1m8.3686985s root=0x7fb1861c77c9f27f0baf8abbd34985ccf5784b9dbf388efbafb0d4de795d2907 segNum=2048 sequence=9748
INFO[0086] Wait for log entry on storage node            finality=1 root=0x7fb1861c77c9f27f0baf8abbd34985ccf5784b9dbf388efbafb0d4de795d2907 txSeq=9748
INFO[0088] Begin to upload file                          nodeNum=2 root=0x9e60c0e1b2d148b5739b4e494db4d283295f779012b6e5cd86b696c70fbca1b0 segNum=2048 sequence=9749
INFO[0154] Completed to upload file                      duration=1m6.528246667s root=0x9e60c0e1b2d148b5739b4e494db4d283295f779012b6e5cd86b696c70fbca1b0 segNum=2048 sequence=9749
INFO[0154] Wait for log entry on storage node            finality=1 root=0x9e60c0e1b2d148b5739b4e494db4d283295f779012b6e5cd86b696c70fbca1b0 txSeq=9749
INFO[0156] Begin to upload file                          nodeNum=2 root=0xc2d8aee59fba0e2309e6495a5f2a08580e1e490012f492cbc870b849fadf23e2 segNum=2048 sequence=9750
INFO[0223] Completed to upload file                      duration=1m7.774469042s root=0xc2d8aee59fba0e2309e6495a5f2a08580e1e490012f492cbc870b849fadf23e2 segNum=2048 sequence=9750
INFO[0223] Wait for log entry on storage node            finality=1 root=0xc2d8aee59fba0e2309e6495a5f2a08580e1e490012f492cbc870b849fadf23e2 txSeq=9750
INFO[0225] Begin to upload file                          nodeNum=2 root=0x5cdf33d9ed98ab726e7096311f8b9831d215231d3d4a4aa8b158751c0d40ec3c segNum=2048 sequence=9751
INFO[0357] Completed to upload file                      duration=2m11.844084s root=0x5cdf33d9ed98ab726e7096311f8b9831d215231d3d4a4aa8b158751c0d40ec3c segNum=2048 sequence=9751
INFO[0357] Wait for log entry on storage node            finality=1 root=0x5cdf33d9ed98ab726e7096311f8b9831d215231d3d4a4aa8b158751c0d40ec3c txSeq=9751
INFO[0358] Begin to upload file                          nodeNum=2 root=0xfccbba152695a15d581d64b6774a132f917144ca967947cdd8f2dd59fb47ccc8 segNum=2048 sequence=9752
INFO[0489] Completed to upload file                      duration=2m10.519130209s root=0xfccbba152695a15d581d64b6774a132f917144ca967947cdd8f2dd59fb47ccc8 segNum=2048 sequence=9752
INFO[0489] Wait for log entry on storage node            finality=1 root=0xfccbba152695a15d581d64b6774a132f917144ca967947cdd8f2dd59fb47ccc8 txSeq=9752
INFO[0490] Begin to upload file                          nodeNum=2 root=0x330642609127d7bf2e1d52941a397e1ac95cb26e4ed67a5cacc9117924ded270 segNum=2048 sequence=9753
INFO[0625] Completed to upload file                      duration=2m14.51339975s root=0x330642609127d7bf2e1d52941a397e1ac95cb26e4ed67a5cacc9117924ded270 segNum=2048 sequence=9753
INFO[0625] Wait for log entry on storage node            finality=1 root=0x330642609127d7bf2e1d52941a397e1ac95cb26e4ed67a5cacc9117924ded270 txSeq=9753
INFO[0626] Begin to upload file                          nodeNum=2 root=0xe555b9487b9f08d147094069f0d677769ac6da984e3378474bc776c6b8293f6b segNum=2048 sequence=9754
INFO[0758] Completed to upload file                      duration=2m11.472026875s root=0xe555b9487b9f08d147094069f0d677769ac6da984e3378474bc776c6b8293f6b segNum=2048 sequence=9754
INFO[0758] Wait for log entry on storage node            finality=1 root=0xe555b9487b9f08d147094069f0d677769ac6da984e3378474bc776c6b8293f6b txSeq=9754
INFO[0759] batch upload took                             duration=12m28.788919333s
INFO[0759] file uploaded in 8 fragments, roots = 0x128424794acfc7a2bd4528dddf9a90a459a285104bb6d1a3d47948f83bf93855,0x7fb1861c77c9f27f0baf8abbd34985ccf5784b9dbf388efbafb0d4de795d2907,0x9e60c0e1b2d148b5739b4e494db4d283295f779012b6e5cd86b696c70fbca1b0,0xc2d8aee59fba0e2309e6495a5f2a08580e1e490012f492cbc870b849fadf23e2,0x5cdf33d9ed98ab726e7096311f8b9831d215231d3d4a4aa8b158751c0d40ec3c,0xfccbba152695a15d581d64b6774a132f917144ca967947cdd8f2dd59fb47ccc8,0x330642609127d7bf2e1d52941a397e1ac95cb26e4ed67a5cacc9117924ded270,0xe555b9487b9f08d147094069f0d677769ac6da984e3378474bc776c6b8293f6b
INFO[0767] Begin to download file from storage nodes     num nodes=9
ERRO[1175] Failed to download segment                    chunks="[539648, 540672)" error="failed after 0 retries: Node: http://34.173.24.9:5678, Method: zgs_downloadSegmentByTxSeq, Message: read tcp4 192.168.1.12:52664->34.173.24.9:5678: i/o timeout" node index=8 segment="580111/(579584-581631)"
ERRO[1497] Failed to download segment                    chunks="[1002496, 1003520)" error="failed after 0 retries: Node: http://34.174.223.105:5678, Method: zgs_downloadSegmentByTxSeq, Message: dialing to the given TCP address timed out" node index=1 segment="580563/(579584-581631)"
ERRO[1593] Failed to download segment                    chunks="[1090560, 1091584)" error="failed after 0 retries: Node: http://34.173.24.9:5678, Method: zgs_downloadSegmentByTxSeq, Message: read tcp4 192.168.1.12:52754->34.173.24.9:5678: i/o timeout" node index=8 segment="580649/(579584-581631)"
^C
liu@air task2 % ls
0x128424794acfc7a2bd4528dddf9a90a459a285104bb6d1a3d47948f83bf93855.temp.download	main.go~
download.go										run.log
download.go~										run.log~
go.mod											task2
go.sum											upload.go
main.go											upload.go~
liu@air task2 % rm -rf 0x128424794acfc7a2bd4528dddf9a90a459a285104bb6d1a3d47948f83bf93855.temp.download 

----

1. split to 8 file
    4GB 计划分 10*400MB，但是实际自动拆分成 8 个 512MB 自动上传

2. 如何撤销一笔交易？？？
3. root 还是 roots 返回？？
上传一部分分片之后，后面的失败了还要重头开始上传？？ 应该没有重新上传

上传好难啊，总共只有 12 个 miner，失败了很多次，都是因为网络问题 timeout，后来开了 vpn 才可以，一次就 ok 了
需要通过 dropped 来排除一些节点


INFO[0014] splitted origin file into 8 fragments, 536870912 bytes each. 
 计划：400*1024*1024*10 = 4194304000
 实际：512*1024*1024*8 = 4294967296

task2 的参数问题：cli 给很多参数提供了默认值，但是 client 实际上没有默认值的，题目问题的是 client使用的时候，哪些没有默认值/又必须传值，看 func 签名

office hour 2 视频有讲解task2 的习题


