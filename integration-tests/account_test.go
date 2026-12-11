package integration_test

import (
	testframework "github.com/cloudfoundry/cloud-service-broker/v2/brokerpaktestframework"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Account vending configuration", func() {
	BeforeEach(func() {
		Expect(mockTerraform.SetTFState([]testframework.TFStateValue{})).To(Succeed())
	})
	AfterEach(func() {
		Expect(mockTerraform.Reset()).To(Succeed())
	})
	It("passes operator-only scope and the disabled gate to HCL", func() {
		_, err := broker.Provision("csb-aws-account", "governed-sandbox", map[string]any{})
		Expect(err).NotTo(HaveOccurred())
		Expect(mockTerraform.FirstTerraformInvocationVars()).To(SatisfyAll(
			HaveKeyWithValue("account_name", "gsa-tts-sandbox"),
			HaveKeyWithValue("parent_ou", "ou-abcd-abcdefgh"),
			HaveKeyWithValue("management_account_id", "123456789012"),
			HaveKeyWithValue("live_enabled", "false"),
		))
	})
})
