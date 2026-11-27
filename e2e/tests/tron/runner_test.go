//go:build e2e

package trone2e_test

import (
	"testing"

	"github.com/stretchr/testify/suite"

	evme2e "github.com/smartcontractkit/mcms/e2e/tests/evm"
)

func TestTRONSuite(t *testing.T) {
	suite.Run(t, new(evme2e.InspectionTestSuite))
	suite.Run(t, new(evme2e.TimelockInspectionTestSuite))
	suite.Run(t, new(evme2e.SetRootTestSuite))
	suite.Run(t, new(evme2e.SigningTestSuite))
}
