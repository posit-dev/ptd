package steps

import (
	"sync"
	"testing"

	"github.com/posit-dev/ptd/lib/types"
	"github.com/pulumi/pulumi/sdk/v3/go/common/resource"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	yamlv2 "gopkg.in/yaml.v2"
)

// helmAWSMocks records created resources for inspection.
type helmAWSMocks struct {
	mu        sync.Mutex
	resources []pulumi.MockResourceArgs
}

func (m *helmAWSMocks) NewResource(args pulumi.MockResourceArgs) (string, resource.PropertyMap, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.resources = append(m.resources, args)
	return args.Name + "_id", args.Inputs, nil
}

func (m *helmAWSMocks) Call(args pulumi.MockCallArgs) (resource.PropertyMap, error) {
	return resource.PropertyMap{}, nil
}

func (m *helmAWSMocks) find(name string) *pulumi.MockResourceArgs {
	m.mu.Lock()
	defer m.mu.Unlock()
	for i := range m.resources {
		if m.resources[i].Name == name {
			return &m.resources[i]
		}
	}
	return nil
}

// runAwsHelmTraefik invokes awsHelmTraefik in isolation with no-op providers/aliases.
func runAwsHelmTraefik(t *testing.T, replicas int) *helmAWSMocks {
	t.Helper()
	return runAwsHelmTraefikWithConfig(t, replicas, types.AWSWorkloadConfig{})
}

// runAwsHelmTraefikWithConfig is runAwsHelmTraefik with an explicit workload config.
func runAwsHelmTraefikWithConfig(t *testing.T, replicas int, cfg types.AWSWorkloadConfig) *helmAWSMocks {
	t.Helper()
	mocks := &helmAWSMocks{}
	noopOpt := pulumi.Aliases(nil)
	withAlias := func(string, string) pulumi.ResourceOption { return pulumi.Aliases(nil) }
	err := pulumi.RunErr(func(ctx *pulumi.Context) error {
		params := awsHelmParams{
			compoundName: "wl01-staging",
			trueName:     "wl01",
			environment:  "staging",
			cfg:          cfg,
		}
		return awsHelmTraefik(ctx, noopOpt, "wl01-staging", "20250101", params, "100", "41.6.0", replicas, withAlias)
	}, pulumi.WithMocks("ptd-aws-workload-helm", "wl01-staging", mocks))
	require.NoError(t, err)
	return mocks
}

func TestAwsHelmTraefikHA(t *testing.T) {
	mocks := runAwsHelmTraefik(t, 3)

	// A dedicated traefik-critical PriorityClass is created.
	pc := mocks.find("wl01-staging-20250101-traefik-critical-priority")
	require.NotNil(t, pc, "traefik-critical PriorityClass not created")
	assert.Equal(t, "traefik-critical", pc.Inputs["metadata"].ObjectValue()["name"].StringValue())
	assert.Equal(t, 1000000000.0, pc.Inputs["value"].NumberValue())

	// The HelmChart CR carries the HA values in its valuesContent YAML.
	chart := mocks.find("wl01-staging-20250101-traefik-helm-release")
	require.NotNil(t, chart, "traefik HelmChart CR not created")
	valuesContent := chart.Inputs["spec"].ObjectValue()["valuesContent"].StringValue()

	var values map[string]interface{}
	require.NoError(t, yamlv2.Unmarshal([]byte(valuesContent), &values))

	deployment := values["deployment"].(map[interface{}]interface{})
	assert.Equal(t, 3, deployment["replicas"])
	assert.Equal(t, "Deployment", deployment["kind"])

	res := values["resources"].(map[interface{}]interface{})
	requests := res["requests"].(map[interface{}]interface{})
	assert.Equal(t, "200m", requests["cpu"])
	assert.Equal(t, "256Mi", requests["memory"])
	assert.Contains(t, res, "limits")

	tsc := values["topologySpreadConstraints"].([]interface{})
	require.Len(t, tsc, 1)
	assert.Equal(t, "kubernetes.io/hostname", tsc[0].(map[interface{}]interface{})["topologyKey"])

	pdb := values["podDisruptionBudget"].(map[interface{}]interface{})
	assert.Equal(t, true, pdb["enabled"])
	assert.Equal(t, 1, pdb["maxUnavailable"])

	assert.Equal(t, "traefik-critical", values["priorityClassName"])
}

// runAwsHelmAlloy invokes awsHelmAlloy in isolation with no-op providers/aliases.
func runAwsHelmAlloy(t *testing.T, controlRoomDomain string) *helmAWSMocks {
	t.Helper()
	mocks := &helmAWSMocks{}
	noopOpt := pulumi.Aliases(nil)
	withAlias := func(string, string) pulumi.ResourceOption { return pulumi.Aliases(nil) }
	withNestedAlias := func(string, string, string) pulumi.ResourceOption { return pulumi.Aliases(nil) }
	err := pulumi.RunErr(func(ctx *pulumi.Context) error {
		params := awsHelmParams{
			compoundName:  "wl01-staging",
			trueName:      "wl01",
			environment:   "staging",
			accountID:     "123456789012",
			region:        "us-east-1",
			mimirPassword: "s3cr3t",
			cfg: types.AWSWorkloadConfig{
				ControlRoomDomain: controlRoomDomain,
			},
		}
		resolved := types.ResolvedAWSComponents{AlloyVersion: "0.12.6"}
		return awsHelmAlloy(ctx, noopOpt, "wl01-staging", "20250101", params, resolved,
			types.AWSWorkloadClusterSpec{}, withAlias, withNestedAlias)
	}, pulumi.WithMocks("ptd-aws-workload-helm", "wl01-staging", mocks))
	require.NoError(t, err)
	return mocks
}

// alloyChartValues unmarshals the Alloy HelmChart CR's valuesContent for inspection.
func alloyChartValues(t *testing.T, mocks *helmAWSMocks) map[string]interface{} {
	t.Helper()
	chart := mocks.find("wl01-staging-20250101-grafana-alloy-release")
	require.NotNil(t, chart, "alloy HelmChart CR not created")
	valuesContent := chart.Inputs["spec"].ObjectValue()["valuesContent"].StringValue()
	var values map[string]interface{}
	require.NoError(t, yamlv2.Unmarshal([]byte(valuesContent), &values))
	return values
}

func TestAwsHelmAlloyWithControlRoom(t *testing.T) {
	mocks := runAwsHelmAlloy(t, "ctrl.example.posit.team")

	// The mimir-auth Secret is created when the workload has a control room.
	secret := mocks.find("wl01-staging-20250101-alloy-mimir-auth")
	require.NotNil(t, secret, "mimir-auth Secret should be created when a control room is configured")

	values := alloyChartValues(t, mocks)

	// The controller carries the mimir-auth volume.
	controller, ok := values["controller"].(map[interface{}]interface{})
	require.True(t, ok, "controller key should be present when a control room is configured")
	volumes := controller["volumes"].(map[interface{}]interface{})
	require.Contains(t, volumes, "extra")

	// The alloy mounts include the mimir-auth mount.
	mounts := values["alloy"].(map[interface{}]interface{})["mounts"].(map[interface{}]interface{})
	require.Contains(t, mounts, "extra", "mimir-auth mount should be present when a control room is configured")
	require.Contains(t, mounts, "varlog")
}

func TestAwsHelmAlloyWithoutControlRoom(t *testing.T) {
	mocks := runAwsHelmAlloy(t, "")

	// The mimir-auth Secret is NOT created when there is no control room.
	secret := mocks.find("wl01-staging-20250101-alloy-mimir-auth")
	require.Nil(t, secret, "mimir-auth Secret should be omitted when there is no control room")

	values := alloyChartValues(t, mocks)

	// The controller key (which only carries the mimir-auth volume on AWS) is omitted entirely.
	_, hasController := values["controller"]
	require.False(t, hasController, "controller key should be omitted when there is no control room")

	// varlog is still present but the mimir-auth mount is gone.
	mounts := values["alloy"].(map[interface{}]interface{})["mounts"].(map[interface{}]interface{})
	require.NotContains(t, mounts, "extra", "mimir-auth mount should be omitted when there is no control room")
	require.Contains(t, mounts, "varlog")
}

func TestAwsHelmTraefikReplicasOverride(t *testing.T) {
	mocks := runAwsHelmTraefik(t, 5)

	chart := mocks.find("wl01-staging-20250101-traefik-helm-release")
	require.NotNil(t, chart)
	valuesContent := chart.Inputs["spec"].ObjectValue()["valuesContent"].StringValue()

	var values map[string]interface{}
	require.NoError(t, yamlv2.Unmarshal([]byte(valuesContent), &values))

	deployment := values["deployment"].(map[interface{}]interface{})
	assert.Equal(t, 5, deployment["replicas"])
}

const grafanaForwardAuthMiddlewares = "kube-system-traefik-forward-auth-add-forwarded-headers@kubernetescrd,kube-system-traefik-forward-auth-main@kubernetescrd"

func TestGrafanaIngressValues(t *testing.T) {
	t.Run("main site opts into forward-auth adds annotation", func(t *testing.T) {
		sites := map[string]types.SiteConfig{
			"main": {Spec: types.SiteConfigSpec{UseTraefikForwardAuth: true}},
		}

		ingress := grafanaIngressValues("example.com", sites)

		annotations, ok := ingress["annotations"].(map[string]interface{})
		assert.True(t, ok, "expected annotations to be present")
		assert.Equal(t, grafanaForwardAuthMiddlewares, annotations["traefik.ingress.kubernetes.io/router.middlewares"])
	})

	t.Run("main site with forward-auth disabled has no annotation", func(t *testing.T) {
		sites := map[string]types.SiteConfig{
			"main": {Spec: types.SiteConfigSpec{UseTraefikForwardAuth: false}},
		}

		ingress := grafanaIngressValues("example.com", sites)

		_, hasAnnotations := ingress["annotations"]
		assert.False(t, hasAnnotations, "expected no annotations when forward-auth disabled")
	})

	t.Run("no main site has no annotation", func(t *testing.T) {
		sites := map[string]types.SiteConfig{
			"other": {Spec: types.SiteConfigSpec{UseTraefikForwardAuth: true}},
		}

		ingress := grafanaIngressValues("example.com", sites)

		_, hasAnnotations := ingress["annotations"]
		assert.False(t, hasAnnotations, "expected no annotations when no main site is present")
	})

	t.Run("nil sites map has no annotation", func(t *testing.T) {
		ingress := grafanaIngressValues("example.com", nil)

		_, hasAnnotations := ingress["annotations"]
		assert.False(t, hasAnnotations, "expected no annotations when sites map is nil")
	})

	t.Run("basic ingress values", func(t *testing.T) {
		ingress := grafanaIngressValues("example.com", nil)

		assert.Equal(t, true, ingress["enabled"])
		assert.Equal(t, []interface{}{"grafana.example.com"}, ingress["hosts"])
		assert.Equal(t, "/", ingress["path"])
	})
}

// grafanaChartINI runs awsHelmGrafana in isolation and returns the rendered grafana.ini values.
func grafanaChartINI(t *testing.T, sites map[string]types.SiteConfig) map[interface{}]interface{} {
	t.Helper()
	mocks := &helmAWSMocks{}
	noopOpt := pulumi.Aliases(nil)
	withAlias := func(string, string) pulumi.ResourceOption { return pulumi.Aliases(nil) }
	err := pulumi.RunErr(func(ctx *pulumi.Context) error {
		params := awsHelmParams{
			compoundName: "wl01-staging",
			trueName:     "wl01",
			environment:  "staging",
			cfg:          types.AWSWorkloadConfig{Sites: sites},
		}
		return awsHelmGrafana(ctx, noopOpt, "wl01-staging", "20250101", params, "8.0.0", withAlias)
	}, pulumi.WithMocks("ptd-aws-workload-helm", "wl01-staging", mocks))
	require.NoError(t, err)

	chart := mocks.find("wl01-staging-20250101-grafana-helm-release")
	require.NotNil(t, chart, "grafana HelmChart CR not created")
	valuesContent := chart.Inputs["spec"].ObjectValue()["valuesContent"].StringValue()
	var values map[string]interface{}
	require.NoError(t, yamlv2.Unmarshal([]byte(valuesContent), &values))
	return values["grafana.ini"].(map[interface{}]interface{})
}

func TestAwsHelmGrafanaAuthProxy(t *testing.T) {
	t.Run("forward-auth enables proxy auth", func(t *testing.T) {
		ini := grafanaChartINI(t, map[string]types.SiteConfig{
			"main": {Spec: types.SiteConfigSpec{Domain: "example.com", UseTraefikForwardAuth: true}},
		})

		proxy, ok := ini["auth.proxy"].(map[interface{}]interface{})
		require.True(t, ok, "auth.proxy should be set when forward-auth is enabled")
		assert.Equal(t, true, proxy["enabled"])
		assert.Equal(t, "X-Forwarded-User", proxy["header_name"])
		assert.Equal(t, true, proxy["auto_sign_up"])
		assert.Contains(t, ini, "auth")
	})

	t.Run("no forward-auth leaves proxy auth off", func(t *testing.T) {
		ini := grafanaChartINI(t, map[string]types.SiteConfig{
			"main": {Spec: types.SiteConfigSpec{Domain: "example.com"}},
		})

		assert.NotContains(t, ini, "auth.proxy", "proxy auth must not trust client headers without forward-auth")
		assert.NotContains(t, ini, "auth")
		assert.Contains(t, ini, "server")
		assert.Contains(t, ini, "database")
	})

	t.Run("forward-auth on a non-main site leaves proxy auth off", func(t *testing.T) {
		ini := grafanaChartINI(t, map[string]types.SiteConfig{
			"main":  {Spec: types.SiteConfigSpec{Domain: "example.com"}},
			"other": {Spec: types.SiteConfigSpec{Domain: "other.example.com", UseTraefikForwardAuth: true}},
		})

		assert.NotContains(t, ini, "auth.proxy")
	})
}

// runAwsHelmKarpenterOverprovisioning invokes awsHelmKarpenterOverprovisioning in isolation.
func runAwsHelmKarpenterOverprovisioning(t *testing.T, nodePools []types.KarpenterNodePool) *helmAWSMocks {
	t.Helper()
	mocks := &helmAWSMocks{}
	noopOpt := pulumi.Aliases(nil)
	withAlias := func(string, string) pulumi.ResourceOption { return pulumi.Aliases(nil) }
	err := pulumi.RunErr(func(ctx *pulumi.Context) error {
		cfg := &types.KarpenterConfig{NodePools: nodePools}
		return awsHelmKarpenterOverprovisioning(ctx, noopOpt, "wl01-staging", "20250101", cfg, withAlias)
	}, pulumi.WithMocks("ptd-aws-workload-helm", "wl01-staging", mocks))
	require.NoError(t, err)
	return mocks
}

// overprovisioningImage returns the container image of an overprovisioning Deployment.
func overprovisioningImage(t *testing.T, mocks *helmAWSMocks, name string) string {
	t.Helper()
	dep := mocks.find(name)
	require.NotNil(t, dep, "overprovisioning Deployment %s not created", name)
	podSpec := dep.Inputs["spec"].ObjectValue()["template"].ObjectValue()["spec"].ObjectValue()
	containers := podSpec["containers"].ArrayValue()
	require.Len(t, containers, 1)
	return containers[0].ObjectValue()["image"].StringValue()
}

func TestAwsHelmKarpenterOverprovisioningImage(t *testing.T) {
	custom := "my-registry.example.com/pause:3.9"
	empty := ""
	mocks := runAwsHelmKarpenterOverprovisioning(t, []types.KarpenterNodePool{
		{Name: "default-pool", OverprovisioningReplicas: 1},
		{Name: "custom-pool", OverprovisioningReplicas: 1, OverprovisioningImage: &custom},
		{Name: "empty-pool", OverprovisioningReplicas: 1, OverprovisioningImage: &empty},
	})

	assert.Equal(t, defaultOverprovisioningImage,
		overprovisioningImage(t, mocks, "wl01-staging-20250101-default-pool-overprovisioning"))
	assert.Equal(t, custom,
		overprovisioningImage(t, mocks, "wl01-staging-20250101-custom-pool-overprovisioning"))
	assert.Equal(t, defaultOverprovisioningImage,
		overprovisioningImage(t, mocks, "wl01-staging-20250101-empty-pool-overprovisioning"))
}

// traefikChartValues unmarshals the Traefik HelmChart CR's valuesContent for inspection.
func traefikChartValues(t *testing.T, mocks *helmAWSMocks) map[string]interface{} {
	t.Helper()
	chart := mocks.find("wl01-staging-20250101-traefik-helm-release")
	require.NotNil(t, chart, "traefik HelmChart CR not created")
	valuesContent := chart.Inputs["spec"].ObjectValue()["valuesContent"].StringValue()
	var values map[string]interface{}
	require.NoError(t, yamlv2.Unmarshal([]byte(valuesContent), &values))
	return values
}

// assertTraefikTrustedIPs checks ports.<entrypoint>.forwardedHeaders.trustedIPs.
func assertTraefikTrustedIPs(t *testing.T, values map[string]interface{}, want []interface{}) {
	t.Helper()
	ports := values["ports"].(map[interface{}]interface{})
	for _, ep := range []string{"web", "websecure"} {
		port, ok := ports[ep].(map[interface{}]interface{})
		require.True(t, ok, "ports.%s missing", ep)
		fh, ok := port["forwardedHeaders"].(map[interface{}]interface{})
		require.True(t, ok, "ports.%s.forwardedHeaders missing", ep)
		assert.Equal(t, want, fh["trustedIPs"], "ports.%s.forwardedHeaders.trustedIPs", ep)
		assert.NotContains(t, fh, "insecure", "ports.%s must not trust all sources", ep)
	}
	// The traefik (dashboard) port is unchanged.
	tp := ports["traefik"].(map[interface{}]interface{})
	assert.Equal(t, 32090, tp["nodePort"])
}

func TestAwsHelmTraefikForwardedHeadersVpcCidr(t *testing.T) {
	mocks := runAwsHelmTraefikWithConfig(t, 2, types.AWSWorkloadConfig{VpcCidr: "10.42.0.0/16"})
	assertTraefikTrustedIPs(t, traefikChartValues(t, mocks), []interface{}{"10.42.0.0/16", calicoPodCIDR})
}

func TestAwsHelmTraefikForwardedHeadersProvisionedVpc(t *testing.T) {
	// A provisioned (existing) VPC CIDR wins over vpc_cidr.
	cfg := types.AWSWorkloadConfig{
		VpcCidr:        "10.42.0.0/16",
		ProvisionedVpc: &types.AWSProvisionedVpc{VpcID: "vpc-123", Cidr: "172.20.0.0/16"},
	}
	mocks := runAwsHelmTraefikWithConfig(t, 2, cfg)
	assertTraefikTrustedIPs(t, traefikChartValues(t, mocks), []interface{}{"172.20.0.0/16", calicoPodCIDR})
}

func TestAwsHelmTraefikForwardedHeadersEmptyProvisionedCidr(t *testing.T) {
	// A provisioned VPC with no cidr must not put an empty entry in trustedIPs;
	// only the pod CIDR is trusted.
	cfg := types.AWSWorkloadConfig{ProvisionedVpc: &types.AWSProvisionedVpc{VpcID: "vpc-123"}}
	mocks := runAwsHelmTraefikWithConfig(t, 2, cfg)
	assertTraefikTrustedIPs(t, traefikChartValues(t, mocks), []interface{}{calicoPodCIDR})
}

func TestAwsHelmTraefikForwardedHeadersDerivedCidr(t *testing.T) {
	// With neither set, the CIDR is derived from the compound name, matching persistent.
	mocks := runAwsHelmTraefik(t, 2)
	want := awsWorkloadVPCCIDR("wl01-staging", types.AWSWorkloadConfig{})
	assert.Regexp(t, `^10\.\d+\.0\.0/16$`, want)
	assertTraefikTrustedIPs(t, traefikChartValues(t, mocks), []interface{}{want, calicoPodCIDR})
}
