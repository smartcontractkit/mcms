//go:build e2e

package common

import (
	"encoding/json"
	"io"
	"os"

	"github.com/ethereum/go-ethereum/common"
	"github.com/stretchr/testify/suite"

	"github.com/smartcontractkit/mcms"
	"github.com/smartcontractkit/mcms/sdk"
	"github.com/smartcontractkit/mcms/types"

	e2e "github.com/smartcontractkit/mcms/e2e/tests"
	testutils "github.com/smartcontractkit/mcms/e2e/utils"
)

// fixtureSigningKey is the fixed key used by proposal-testing.json and its expected signature.
const fixtureSigningKey = "0x59c6995e998f97a5a0044966f0945389dc9e86dae88c7a8412f4603b6b78690d"

// SigningTestSuite tests signing a proposal and converting back to a file
type SigningTestSuite struct {
	suite.Suite
	e2e.TestSetup
}

// SetupSuite runs before the test suite
func (s *SigningTestSuite) SetupSuite() {
	s.TestSetup = *e2e.InitializeSharedTestSetup(s.T())
}

func (s *SigningTestSuite) TestReadAndSign() {
	file, err := testutils.ReadFixture("proposal-testing.json")
	s.Require().NoError(err, "Failed to read fixture") // Check immediately after ReadFixture
	defer func(file *os.File) {
		if file != nil {
			err = file.Close()
			s.Require().NoError(err, "Failed to close file")
		}
	}(file)
	s.Require().NoError(err)
	proposal, err := mcms.NewProposal(file)
	s.Require().NoError(err)
	s.Require().NotNil(proposal)

	inspectors := map[types.ChainSelector]sdk.Inspector{} // empty
	signable, err := mcms.NewSignable(proposal, inspectors)
	s.Require().NoError(err)
	signature, err := signable.SignAndAppend(
		mcms.NewPrivateKeySigner(testutils.ParsePrivateKey(fixtureSigningKey)),
	)
	s.Require().NoError(err)
	expected := types.Signature{
		R: common.HexToHash("0xfadfad48c6c8a7e2af4dfcf257002cdc52eb0654e50a6ea9bc3c42a995858265"),
		S: common.HexToHash("0x3b401f8d2bb9b66b51c0e3aec2e179f40431f50e45cd21e96aba7e5f291e91a4"),
		V: 0,
	}
	s.Require().Equal(expected, signature)
	// Write the proposal back to a temp file
	tmpFile, err := os.CreateTemp("", "signed-proposal-*.json")
	s.Require().NoError(err)
	defer func(name string) {
		err = os.Remove(name)
		s.Require().NoError(err, "Failed to remove temp file")
	}(tmpFile.Name())
	err = mcms.WriteProposal(tmpFile, proposal)
	s.Require().NoError(err)

	// Read back the written proposal
	_, err = tmpFile.Seek(0, io.SeekStart)
	s.Require().NoError(err, "Failed to reset file pointer to the start")

	writtenProposal, err := mcms.NewProposal(tmpFile)
	s.Require().NoError(err)

	// Validate the appended signature
	signedProposalJSON, err := json.Marshal(writtenProposal)
	s.Require().NoError(err)

	var parsedProposal map[string]any
	err = json.Unmarshal(signedProposalJSON, &parsedProposal)
	s.Require().NoError(err)

	// Ensure the signature is present and matches
	signatures, ok := parsedProposal["signatures"].([]any)
	s.Require().True(ok, "Signatures field is missing or of the wrong type")
	s.Require().NotEmpty(signatures, "Signatures field is empty")

	// Verify the appended signature matches the expected value
	appendedSignature := signatures[len(signatures)-1].(map[string]any)
	s.Require().Equal(expected.R.Hex(), appendedSignature["R"])
	s.Require().Equal(expected.S.Hex(), appendedSignature["S"])
	s.Require().InDelta(expected.V, appendedSignature["V"], 1e-9)
}
