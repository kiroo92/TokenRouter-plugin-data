package payment

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// TestPreparePaymentConfigRechargePartialUpdates changes only one half of the
// campaign's mode/tier pair. Existing values must participate in validation so
// switching a large bonus to discount cannot create a nonpositive payment.
func TestPreparePaymentConfigRechargePartialUpdates(t *testing.T) {
	discount := RechargeBonusModeDiscount
	stored := map[string]string{SettingRechargeBonusTiers: `[{"min_amount":10,"bonus_percent":100}]`}
	_, err := PreparePaymentConfigWithCurrent(UpdatePaymentConfigRequest{RechargeBonusMode: &discount}, stored)
	require.Error(t, err)
	tiers := []RechargeBonusTier{{MinAmount: 10, BonusPercent: 100}}
	_, err = PreparePaymentConfigWithCurrent(UpdatePaymentConfigRequest{RechargeBonusTiers: &tiers}, map[string]string{SettingRechargeBonusMode: discount})
	require.Error(t, err)
	tiers = []RechargeBonusTier{}
	values, err := PreparePaymentConfigWithCurrent(UpdatePaymentConfigRequest{RechargeBonusTiers: &tiers, RechargeBonusMode: &discount}, stored)
	require.NoError(t, err)
	require.JSONEq(t, `[]`, values[SettingRechargeBonusTiers])
	values, err = PreparePaymentConfigWithCurrent(UpdatePaymentConfigRequest{}, stored)
	require.NoError(t, err)
	require.Empty(t, values)
}

// TestPreparePaymentConfigRechargeDeadline validates explicit timezone input and
// clearing semantics. A notice update must not rewrite tiers or mode, and a
// deadline must round-trip as the same instant in UTC.
func TestPreparePaymentConfigRechargeDeadline(t *testing.T) {
	deadline := "2027-11-12T23:59:00+08:00"
	notice := "Recharge offer"
	values, err := PreparePaymentConfigWithCurrent(UpdatePaymentConfigRequest{RechargeBonusEndsAt: &deadline, RechargeBonusNotice: &notice}, nil)
	require.NoError(t, err)
	require.Equal(t, "2027-11-12T15:59:00Z", values[SettingRechargeBonusEndsAt])
	require.Equal(t, notice, values[SettingRechargeBonusNotice])
	require.Len(t, values, 2)
	deadline = ""
	values, err = PreparePaymentConfigWithCurrent(UpdatePaymentConfigRequest{RechargeBonusEndsAt: &deadline}, nil)
	require.NoError(t, err)
	require.Contains(t, values, SettingRechargeBonusEndsAt)
	require.Empty(t, values[SettingRechargeBonusEndsAt])
	deadline = "2027-11-12T23:59"
	_, err = PreparePaymentConfigWithCurrent(UpdatePaymentConfigRequest{RechargeBonusEndsAt: &deadline}, nil)
	require.Error(t, err)
}
