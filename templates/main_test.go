// Package main had the tests for the templates
package main_test

import (
	"os"
	"testing"

	"github.com/getoutreach/stencil/pkg/stenciltest"
	"github.com/magefile/mage/sh"
)

// fakeDockerPullRegistry sets the BOX_DOCKER_PULL_IMAGE_REGISTRY environment
// variable to a fake value for the duration of the test.
func fakeDockerPullRegistry(t *testing.T) {
	t.Helper()
	t.Setenv("BOX_DOCKER_PULL_IMAGE_REGISTRY", "registry.example.com/foo")
}

func TestRenderAPIGoSuccess(t *testing.T) {
	// NOTE: 2022-07-06 For the moment, we cannot change the `Name` field of
	// the ServiceManifest used by the `Run()` method in stenciltest, which is
	// why this test does not verify correct handling of odd service names.
	assertTemplateSnapshot(t, "api/api.go.tpl", nil)
}

func TestOSSCopyright(t *testing.T) {
	assertTemplateSnapshot(t, "cmd/main.go.tpl", map[string]any{
		"oss": true,
	})
}

func TestRenderDeploymentConfig(t *testing.T) {
	assertTemplateSnapshot(t, "deployments/appname/app.config.jsonnet.tpl", nil)
}

func TestRenderDeploymentJsonnet(t *testing.T) {
	assertTemplateSnapshot(t, "deployments/appname/app.jsonnet.tpl", datadogEnabled(map[string]any{
		"mixins": []any{"c", "b", "a"}, // These should be sorted alphabetically in the snapshot
	}))
}

func TestRenderDeploymentJsonnet_Canary(t *testing.T) {
	assertTemplateSnapshot(t, "deployments/appname/app.jsonnet.tpl", datadogEnabled(map[string]any{
		"deployment": map[string]any{
			"strategy": "canary",
		},
		"service": true,
		"serviceActivities": []any{
			"http",
			"grpc",
		},
		"slack": "hello",
	}))
}

func TestRenderDeploymentJsonnet_Canary_emptyServiceActivities(t *testing.T) {
	assertTemplateSnapshot(t, "deployments/appname/app.jsonnet.tpl", datadogEnabled(map[string]any{
		"deployment": map[string]any{
			"strategy": "canary",
		},
		"service":           true,
		"serviceActivities": []any{},
		"slack":             "hello",
	}))
}

func TestRenderDeploymentJsonnetWithHPA(t *testing.T) {
	assertTemplateSnapshot(t, "deployments/appname/app.jsonnet.tpl", datadogEnabled(map[string]any{
		"hpa": map[string]any{
			"enabled":        true,
			"cpuUtilization": 50,
			"scaleDown": map[string]any{
				"stabilizationWindowSeconds": 1200,
			},
			"scaleUp": map[string]any{
				"stabilizationWindowSeconds": 300,
			},
			"metrics": map[string]any{
				"cpu": map[string]any{
					"averageUtilization": 75,
				},
			},
			"env": map[string]any{
				"staging": map[string]any{
					"maxReplicas": 4,
					"minReplicas": 1,
				},
				"production": map[string]any{
					"maxReplicas": 32,
					"minReplicas": 1,
				},
			},
		},
		"enableReloader": true,
	}))
}

func TestRenderDeploymentJsonnet_AdditionalAllowedMetrics(t *testing.T) {
	assertTemplateSnapshot(t, "deployments/appname/app.jsonnet.tpl", datadogEnabled(map[string]any{
		"additionalAllowedMetrics": []any{
			"my_custom_counter",
			"my_custom_histogram_bucket",
		},
	}))
}

// TestRenderDeploymentJsonnet_DatadogDisabled asserts that the Datadog scrape
// annotations are left out by default, even when metrics asks for Datadog.
func TestRenderDeploymentJsonnet_DatadogDisabled(t *testing.T) {
	assertTemplateSnapshot(t, "deployments/appname/app.jsonnet.tpl", map[string]any{
		"metrics":                  "dual",
		"additionalAllowedMetrics": []any{"my_custom_counter"},
	})
}

// datadogEnabled sets terraform.datadog.enabled to true in args and returns them.
func datadogEnabled(args map[string]any) map[string]any {
	args["terraform"] = map[string]any{"datadog": map[string]any{"enabled": true}}
	return args
}

func TestRenderDeploymentOverride(t *testing.T) {
	assertTemplateSnapshot(t, "deployments/appname/app.override.jsonnet.tpl", nil)
}

func TestRenderDeploymentDockerfile(t *testing.T) {
	fakeDockerPullRegistry(t)
	assertTemplateSnapshot(t, "deployments/appname/Dockerfile.tpl", map[string]any{
		"service": true,
		// Setting versions to avoid needing to update snapshots every
		// time default versions change.
		"versions": map[string]any{
			"go":     "1.0",
			"alpine": "3.1",
		},
	})
}

func TestRenderDeploymentDockerfileForCLI(t *testing.T) {
	fakeDockerPullRegistry(t)
	assertTemplateSnapshot(t, "deployments/appname/Dockerfile.tpl", map[string]any{
		"service": false,
		"commands": []any{
			"testing",
		},
		"deployments": map[string]any{
			"buildContainerForCLI": true,
		},
		// Setting versions to avoid needing to update snapshots every
		// time default versions change.
		"versions": map[string]any{
			"go":     "1.0",
			"alpine": "3.1",
		},
	})
}

func TestRenderDependabot(t *testing.T) {
	assertTemplateSnapshot(t, ".github/dependabot.yml.tpl", map[string]any{
		"service":           true,
		"serviceActivities": []any{"grpc"},
		"grpcClients":       []any{"node"},
	})
}

func TestBasicGoMod(t *testing.T) {
	st := newStencilTestWithGolangPlugin(t, "go.mod.tpl", nil)
	st.Run(stenciltest.RegenerateSnapshots())
}

func TestMergeGoMod(t *testing.T) {
	st := newStencilTestWithGolangPlugin(t, "go.mod.tpl", nil)

	// HACK: We need to support copying arbitrary files in stenciltest so we
	// don't have to pollute the current working directory with a go.mod file.
	if err := sh.Copy("go.mod", ".snapshots/testdata/go.mod"); err != nil {
		t.Fatal(err)
	}
	defer os.Remove("go.mod")

	st.Run(stenciltest.RegenerateSnapshots())
}

func TestGoModStanzaVersion(t *testing.T) {
	st := newStencilTestWithGolangPlugin(t, "go.mod.tpl", map[string]any{
		"go": map[string]any{
			"stanza": "1.19",
		},
	})
	st.Run(stenciltest.RegenerateSnapshots())
}

func TestDevenvYaml(t *testing.T) {
	assertTemplateSnapshot(t, "devenv.yaml.tpl", map[string]any{
		"service": true,
		"dependencies": map[string]any{
			"required": []any{
				"def",
				"abc",
			},
			"optional": []any{
				"jkl",
				"ghi",
			},
		},
	})
}

func TestNonServiceDevenvYaml(t *testing.T) {
	assertTemplateSnapshot(t, "devenv.yaml.tpl", nil)
}

func TestDevspaceYaml(t *testing.T) {
	fakeDockerPullRegistry(t)
	assertTemplateSnapshot(t, "devspace.yaml.tpl", map[string]any{
		"service": true,
	})
}

func TestVSCodeLaunchConfig(t *testing.T) {
	assertTemplateSnapshot(t, ".vscode/launch.json.tpl", map[string]any{
		"service": true,
	})
}

func TestVSCodePrivateEnv(t *testing.T) {
	assertTemplateSnapshot(t, ".vscode/private.env.tpl", map[string]any{
		"service": true,
	})
}

func TestVSCodePrivateEnvNonService(t *testing.T) {
	assertTemplateSnapshot(t, ".vscode/private.env.tpl", nil)
}

func TestVSCodeSettingsConfig(t *testing.T) {
	assertTemplateSnapshot(t, ".vscode/settings.json.tpl", nil)
}

func TestVSCodeSettingsConfigGofumpt(t *testing.T) {
	assertTemplateSnapshot(t, ".vscode/settings.json.tpl", map[string]any{
		"go": map[string]any{
			"formatter": "gofumpt",
		},
	})
}

func TestGRPCServerRPC(t *testing.T) {
	assertTemplateSnapshot(t, "internal/appName/rpc/rpc.go.tpl", map[string]any{
		"service": true,
		"serviceActivities": []any{
			"grpc",
		},
	})
}

func TestGoreleaserYml(t *testing.T) {
	assertTemplateSnapshot(t, ".goreleaser.yml.tpl", map[string]any{
		"commands": []any{
			"cmd1",
			"cmd2",
			"cmd3-sub1",
			"cmd3-sub2",
			"cmd4_sub1",
		},
	})
}

func TestRenderGolangcilintYaml(t *testing.T) {
	assertTemplateSnapshot(t, "scripts/golangci.yml.tpl", map[string]any{
		"lintroller": "platinum",
	})
}

func TestRenderGolangcilintYamlGofumpt(t *testing.T) {
	assertTemplateSnapshot(t, "scripts/golangci.yml.tpl", map[string]any{
		"lintroller": "platinum",
		"go": map[string]any{
			"formatter": "gofumpt",
		},
	})
}

func TestRenderGolangcilintYamlStrict(t *testing.T) {
	assertTemplateSnapshot(t, "scripts/golangci.yml.tpl", map[string]any{
		"lintroller": "platinum",
		"go": map[string]any{
			"linters": map[string]any{
				"strict": true,
			},
		},
	})
}

func TestUrfaveCLIV2(t *testing.T) {
	assertTemplateSnapshot(t, "cmd/main_cli.go.tpl", map[string]any{
		"commands": []any{
			"cmd1",
		},
		"versions": map[string]any{
			"urfave-cli": "v2",
		},
	})
}

func TestUrfaveCLIV3(t *testing.T) {
	assertTemplateSnapshot(t, "cmd/main_cli.go.tpl", map[string]any{
		"commands": []any{
			"cmd1",
		},
		"versions": map[string]any{
			"urfave-cli": "v3",
		},
	})
}

func TestCLIDisableTelemetry(t *testing.T) {
	assertTemplateSnapshot(t, "cmd/main_cli.go.tpl", map[string]any{
		"commands": []any{
			map[string]any{
				"cmd1": map[string]any{
					"telemetryEnabled": false,
				},
			},
		},
	})
}

func TestRenderNodeJSPackageHJSON(t *testing.T) {
	assertTemplateSnapshot(t, "api/clients/node/package.hjson.tpl", map[string]any{
		"service":           true,
		"serviceActivities": []any{"grpc"},
		"grpcClients":       []any{"node"},
	})
}

func TestRenderAppConfig(t *testing.T) {
	assertTemplateSnapshot(t, "internal/appName/config.go.tpl", map[string]any{
		"service": true,
	})
}

func TestRenderAppConfigWithK8sYamlParser(t *testing.T) {
	assertTemplateSnapshot(t, "internal/appName/config.go.tpl", map[string]any{
		"service": true,
		"kubernetes": map[string]any{
			"useK8sYamlParser": true,
		},
	})
}
