.PHONY: test-socks-rename-gate

test-socks-rename-gate:
	go test ./internal/speedtest -count=1 -run 'TestNodeToMihomoProxySocks'
	go test ./internal/service -count=1 -run 'TestRetargetNodeTag|TestRemoveNodeTagPrunesFromChain|TestSyncChainNodesPrunesDeletedManualNode|TestSyncChainNodesKeepsDisabledManualNodeRefs'
	go test ./internal/api -count=1 -run 'TestUpdateManualNode|TestDeleteManualNode'
