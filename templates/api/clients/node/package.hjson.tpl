{{- $_ := stencil.ApplyTemplate "skipGrpcClient" "node" -}}
{{- $deps := stencil.ApplyTemplate "dependencies" | fromYaml -}}
{{- if stencil.ApplyTemplate "grpcClientEnabled" "node" -}}
{{- range $deps.conflicts -}}
{{- fail . -}}
{{- end -}}
{{- end -}}
{
  // This file is not automatically turned into package.json
  // In order to do so, run: `make gogenerate` in the root
  // of this repository.

  "name": "@getoutreach/{{ .Config.Name }}-client",
  "version": "0.0.1",
  "description": "{{ .Config.Name }} client implementation",
  "main": "dist/index.js",
  "repository": "https://github.com/getoutreach/{{ .Config.Name }}",
  "files": [
    // <<Stencil::Block(nodeDistFiles)>>
{{ file.Block "nodeDistFiles" }}
    // <</Stencil::Block>>
    "dist"
  ],
  "license": "UNLICENSED",
  "dependencies": {
    // <<Stencil::Block(nodeDependencies)>>
{{ file.Block "nodeDependencies" }}
    // <</Stencil::Block>>
  {{- range $name, $d := $deps.nodejs.dependencies }}
    "{{ $name }}": "{{ $d.version }}",
  {{- end }}
  },
  "devDependencies": {
    // <<Stencil::Block(nodeDevDependencies)>>
{{ file.Block "nodeDevDependencies" }}
    // <</Stencil::Block>>
  {{- range $name, $d := $deps.nodejs.devDependencies }}
    "{{ $name }}": "{{ $d.version }}",
  {{- end }}
  },
{{- if not (empty $deps.nodejs.yarnResolutions) }}
  "resolutions": {
  {{- range $name, $resolution := $deps.nodejs.yarnResolutions }}
    {{ $name | quote }}: {{ $resolution.version | quote }}
  {{- end }}
  },
{{- end }}
  "scripts": {
    // <<Stencil::Block(nodeScripts)>>
{{ file.Block "nodeScripts" }}
    // <</Stencil::Block>>
    "build": "npm-run-all clean tsc",
    "ci": "npm-run-all pretty lint test-ci",
    "clean": "rm -rf dist",
    "lint": "oxlint -c .oxlintrc.json src",
    "lint-fix": "oxlint -c .oxlintrc.json --fix src",
    "pre-commit": "npm-run-all pretty lint",
    "prepublishOnly": "yarn install; yarn build",
    "pretty": "prettier --check \"src/**/*.ts\"",
    "pretty-fix": "prettier --write \"src/**/*.ts\"",
    "test": "NODE_ENV=test jest --watch \"./src/\"",
    "test-ci": "NODE_ENV=test jest \"./src/\"",
    "tsc": "node -r tsconfig-paths/register ./node_modules/.bin/tsc -p tsconfig.production.json && node ./scripts/copy-definitions.js"
  },
  "moduleDirectories": [
    "node_modules",
    "src"
  ],
  "moduleFileExtensions": [
    "ts",
    "js"
  ]
}
