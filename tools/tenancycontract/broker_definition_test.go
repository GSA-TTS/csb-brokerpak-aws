package tenancycontract

import (
	"os"
	"strings"
	"testing"

	"github.com/cloudfoundry/cloud-service-broker/v2/pkg/providers/tf"
	"github.com/cloudfoundry/cloud-service-broker/v2/pkg/varcontext/interpolation"
	"github.com/spf13/viper"
	"gopkg.in/yaml.v3"
)

func TestBrokerDefinition(t *testing.T) {
	data, err := os.ReadFile("../../aws-account.yml")
	if err != nil {
		t.Fatal(err)
	}
	var definition tf.TfServiceDefinitionV1
	if err := yaml.Unmarshal(data, &definition); err != nil {
		t.Fatal(err)
	}
	if err := definition.ProvisionSettings.LoadTemplate("../.."); err != nil {
		t.Fatal(err)
	}
	if err := definition.Validate(); err != nil {
		t.Fatal(err)
	}
	for _, input := range definition.ProvisionSettings.Computed {
		expression, ok := input.Default.(string)
		if !ok {
			t.Fatal("expected string expression")
		}
		if strings.HasPrefix(expression, "${config(\"") {
			key := strings.TrimSuffix(strings.TrimPrefix(expression, "${config(\""), "\")}")
			viper.Set(key, "test-value")
		}
		if _, err := interpolation.Eval(expression, map[string]any{"request.default_labels": map[string]string{}}); err != nil {
			t.Fatal(err)
		}
	}
}
