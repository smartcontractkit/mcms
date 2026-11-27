package e2e

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/aptos-labs/aptos-go-sdk"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/gagliardetto/solana-go/rpc"
	"github.com/gagliardetto/solana-go/rpc/ws"
	"github.com/joho/godotenv"
	chainsel "github.com/smartcontractkit/chain-selectors"
	"github.com/stretchr/testify/require"
	"github.com/xssnick/tonutils-go/ton"

	"github.com/smartcontractkit/chainlink-common/pkg/logger"
	tonchain "github.com/smartcontractkit/chainlink-ton/pkg/ton/chain"
	"github.com/smartcontractkit/chainlink-tron/relayer/tronevm"

	cslclient "github.com/smartcontractkit/chainlink-sui/relayer/client"

	suisdk "github.com/smartcontractkit/mcms/sdk/sui"

	cldfevm "github.com/smartcontractkit/chainlink-deployments-framework/chain/evm"
	"github.com/smartcontractkit/chainlink-testing-framework/framework"
	"github.com/smartcontractkit/chainlink-testing-framework/framework/components/blockchain"
	"github.com/smartcontractkit/freeport"
)

// Shared test setup
var (
	sharedSetup       *TestSetup
	setupOnce         sync.Once
	_, fileName, _, _ = runtime.Caller(0)
	ProjectRoot       = filepath.Dir(filepath.Dir(filepath.Dir(fileName)))
)

// Config defines the blockchain configuration
type Config struct {
	BlockchainA *blockchain.Input `toml:"evm_config_a"`
	BlockchainB *blockchain.Input `toml:"evm_config_b"`
	TronChainA  *blockchain.Input `toml:"tron_config_a"`
	SolanaChain *blockchain.Input `toml:"solana_config"`
	AptosChain  *blockchain.Input `toml:"aptos_config"`
	SuiChain    *blockchain.Input `toml:"sui_config"`
	TonChain    *blockchain.Input `toml:"ton_config"`
	CantonChain *blockchain.Input `toml:"canton_config"`

	Settings struct {
		PrivateKeys     []string `toml:"private_keys"`
		LocalSuiNodeURL string   `toml:"local_sui_node_url,omitempty"`
	} `toml:"settings"`
}

// TestSetup holds common setup for E2E test suites
type TestSetup struct {
	ClientA          cldfevm.OnchainClient
	ClientB          cldfevm.OnchainClient
	SolanaClient     *rpc.Client
	SolanaWSClient   *ws.Client
	AptosRPCClient   *aptos.NodeClient
	SolanaBlockchain *blockchain.Output
	AptosBlockchain  *blockchain.Output
	SuiClient        cslclient.BindingsClient
	SuiBlockchain    *blockchain.Output
	SuiNodeURL       string
	TonClient        *ton.APIClient
	TonBlockchain    *blockchain.Output
	CantonBlockchain *blockchain.Output
	Config
}

// SignerAddresses derives the two non-deployer signer addresses from config keys.
func (s *TestSetup) SignerAddresses() []common.Address {
	if len(s.Settings.PrivateKeys) < 3 {
		return nil
	}
	out := make([]common.Address, 0, 2)
	for _, idx := range []int{2, 1} {
		key, err := crypto.HexToECDSA(strings.TrimPrefix(s.Settings.PrivateKeys[idx], "0x"))
		if err != nil {
			return nil
		}
		out = append(out, crypto.PubkeyToAddress(key.PublicKey))
	}
	return out
}

// InitializeSharedTestSetup ensures the TestSetup is initialized only once
func InitializeSharedTestSetup(t *testing.T) *TestSetup {
	t.Helper()

	var clientA cldfevm.OnchainClient
	var clientB cldfevm.OnchainClient
	var ethBlockChainOutputA *blockchain.Output
	var ethBlockChainOutputB *blockchain.Output
	setupOnce.Do(func() {
		ctx := context.Background()
		in, err := framework.Load[Config](t)
		if err != nil {
			t.Fatalf("Failed to load configuration: %v", err)
		}

		// Fallback to .env if private_keys is not defined in the config.
		if len(in.Settings.PrivateKeys) == 0 {
			t.Log("No private_keys found in config. Falling back to .env variable...")
			err = godotenv.Load("../custom_configs/.env")
			if err != nil {
				t.Logf("Failed to load .env file: %v", err)
			}

			envKeys := os.Getenv("PRIVATE_KEYS_E2E")
			if envKeys == "" {
				t.Fatalf("No private_keys found in config,.env or env variables")
			}

			in.Settings.PrivateKeys = strings.Split(envKeys, ",")
			t.Logf("Loaded %d private keys from .env", len(in.Settings.PrivateKeys))
		} else {
			t.Logf("Loaded %d private keys from config", len(in.Settings.PrivateKeys))
		}

		switch {
		case in.TronChainA != nil:
			ports := freeport.GetN(t, 1)
			in.TronChainA.Port = strconv.Itoa(ports[0])
			ethBlockChainOutputA, err = blockchain.NewBlockchainNetwork(in.TronChainA)
			if err != nil {
				t.Fatalf("Failed to initialize TRON blockchain: %v", err)
			}
			// The EVM tooling/MCMS path uses the TRON EVM selector, not the native TRON family.
			ethBlockChainOutputA.Family = chainsel.FamilyEVM
			clientA, err = tronevm.NewClientFromHex(
				ethBlockChainOutputA.Nodes[0].ExternalHTTPUrl,
				strings.TrimPrefix(in.Settings.PrivateKeys[0], "0x"),
			)
			if err != nil {
				t.Fatalf("Failed to initialize TRON EVM client: %v", err)
			}
			// Reuse the EVM test suites against the TRON chain.
			in.BlockchainA = in.TronChainA
			in.BlockchainA.Out = ethBlockChainOutputA
		case in.BlockchainA != nil:
			ethBlockChainOutputA, err = blockchain.NewBlockchainNetwork(in.BlockchainA)
			if err != nil {
				t.Fatalf("Failed to initialize blockchain network: %v", err)
			}
			clientA, err = ethclient.DialContext(context.Background(), ethBlockChainOutputA.Nodes[0].ExternalWSUrl)
			if err != nil {
				t.Fatalf("Failed to initialize Ethereum client: %v", err)
			}
		}

		if in.BlockchainB != nil {
			ethBlockChainOutputB, err = blockchain.NewBlockchainNetwork(in.BlockchainB)
			if err != nil {
				t.Fatalf("Failed to initialize blockchain network: %v", err)
			}
			clientB, err = ethclient.DialContext(context.Background(), ethBlockChainOutputB.Nodes[0].ExternalWSUrl)
			if err != nil {
				t.Fatalf("Failed to initialize Ethereum client: %v", err)
			}
		}

		var solanaClient *rpc.Client
		var solanaWsClient *ws.Client
		var solanaBlockChainOutput *blockchain.Output
		if in.SolanaChain != nil {
			if in.SolanaChain.ContractsDir == "" {
				in.SolanaChain.ContractsDir = filepath.Join(ProjectRoot, "/e2e/artifacts/solana")
			}

			// Initialize Solana client
			solanaBlockChainOutput, err = blockchain.NewBlockchainNetwork(in.SolanaChain)
			if err != nil {
				t.Fatalf("Failed to initialize solana blockchain: %v", err)
			}

			solanaClient = rpc.New(solanaBlockChainOutput.Nodes[0].ExternalHTTPUrl)
			solanaWsClient, err = ws.Connect(ctx, solanaBlockChainOutput.Nodes[0].ExternalWSUrl)
			if err != nil {
				t.Fatalf("Failed to initialize Solana WS client: %v", err)
			}

			// Test the connection by checking the health of the RPC node
			var health string
			health, err = solanaClient.GetHealth(ctx)
			if err != nil {
				t.Fatalf("Failed to connect to Solana RPC: %v", err)
			}

			if health == rpc.HealthOk {
				t.Log("Connection to Solana RPC is successful!")
			} else {
				t.Fatal("Connection established, but node health is not OK.")
			}
		}

		var (
			aptosClient           *aptos.NodeClient
			aptosBlockchainOutput *blockchain.Output
		)
		if in.AptosChain != nil {
			aptosBlockchainOutput, err = blockchain.NewBlockchainNetwork(in.AptosChain)
			require.NoError(t, err, "Failed to initialize Aptos blockchain")

			nodeURL := fmt.Sprintf("%v/v1", aptosBlockchainOutput.Nodes[0].ExternalHTTPUrl)

			aptosClient, err = aptos.NewNodeClient(nodeURL, 0)
			require.NoError(t, err, "Failed to initialize Aptos RPC client")

			// Test liveness, will also fetch ChainID
			t.Logf("Initialized Aptos RPC client @ %s", nodeURL)
			nodeInfo, infoErr := aptosClient.Info()
			require.NoError(t, infoErr, "Failed to get Aptos node info")
			require.NotEmpty(t, nodeInfo.LedgerVersionStr)
			in.AptosChain.ChainID = strconv.FormatUint(uint64(nodeInfo.ChainId), 10)
		}

		var (
			suiClient           cslclient.BindingsClient
			suiBlockchainOutput *blockchain.Output
			suiNodeURL          string
		)
		suiLog := logger.Test(t)
		if in.Settings.LocalSuiNodeURL != "" {
			// Connect to local Sui node (highest priority)
			suiNodeURL = in.Settings.LocalSuiNodeURL
			var clientErr error
			suiClient, clientErr = suisdk.NewBindingsClientFromNodeURL(suiLog, suiNodeURL, "")
			require.NoError(t, clientErr, "Failed to create Sui gRPC client")
			t.Logf("Connected to local Sui node @ %s", suiNodeURL)
		} else if in.SuiChain != nil {
			// Use blockchain network setup (fallback)
			ports := freeport.GetN(t, 2)
			port := ports[0]
			faucetPort := ports[1]
			in.SuiChain.Port = strconv.Itoa(port)
			in.SuiChain.FaucetPort = strconv.Itoa(faucetPort)

			suiBlockchainOutput, err = blockchain.NewBlockchainNetwork(in.SuiChain)
			require.NoError(t, err, "Failed to initialize Sui blockchain")

			suiNodeURL = suiBlockchainOutput.Nodes[0].ExternalHTTPUrl
			var clientErr error
			suiClient, clientErr = suisdk.NewBindingsClientFromNodeURL(suiLog, suiNodeURL, "")
			require.NoError(t, clientErr, "Failed to create Sui gRPC client")

			// Test liveness, will also fetch ChainID
			t.Logf("Initialized Sui gRPC client @ %s", suiNodeURL)
		}

		var (
			tonClient           *ton.APIClient
			tonBlockchainOutput *blockchain.Output
		)
		if in.TonChain != nil {
			// Use blockchain network setup (fallback)
			ports := freeport.GetN(t, 2)
			port := ports[0]
			faucetPort := ports[1]
			in.TonChain.Port = strconv.Itoa(port)
			in.TonChain.FaucetPort = strconv.Itoa(faucetPort)

			tonBlockchainOutput, err = blockchain.NewBlockchainNetwork(in.TonChain)
			require.NoError(t, err, "Failed to initialize TON blockchain")

			nodeURL := tonBlockchainOutput.Nodes[0].ExternalHTTPUrl
			pool, poolErr := tonchain.CreateLiteserverConnectionPool(ctx, nodeURL)
			require.NoError(t, poolErr, "Failed to initialize TON client - failed to create liteserver connection pool")
			tonClient = ton.NewAPIClient(pool, ton.ProofCheckPolicyFast)

			// Test liveness, will also fetch ChainID
			t.Logf("Initialized TON RPC client @ %s", nodeURL)
		}

		var (
			cantonBlockchainOutput *blockchain.Output
		)
		if in.CantonChain != nil {
			// Use blockchain network setup (fallback)
			ports := freeport.GetN(t, 2)
			port := ports[0]
			faucetPort := ports[1]
			in.CantonChain.Port = strconv.Itoa(port)
			in.CantonChain.FaucetPort = strconv.Itoa(faucetPort)

			cantonBlockchainOutput, err = blockchain.NewBlockchainNetwork(in.CantonChain)
			require.NoError(t, err, "Failed to initialize Canton blockchain")
		}

		sharedSetup = &TestSetup{
			ClientA:          clientA,
			ClientB:          clientB,
			SolanaClient:     solanaClient,
			SolanaWSClient:   solanaWsClient,
			AptosRPCClient:   aptosClient,
			SolanaBlockchain: solanaBlockChainOutput,
			AptosBlockchain:  aptosBlockchainOutput,
			SuiClient:        suiClient,
			SuiBlockchain:    suiBlockchainOutput,
			SuiNodeURL:       suiNodeURL,
			TonClient:        tonClient,
			TonBlockchain:    tonBlockchainOutput,
			CantonBlockchain: cantonBlockchainOutput,
			Config:           *in,
		}
	})

	return sharedSetup
}
