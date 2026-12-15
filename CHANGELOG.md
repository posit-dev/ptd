## [1.46.2](https://github.com/posit-dev/ptd/compare/v1.46.1...v1.46.2) (2026-12-15)


### Bug Fixes

* **helm:** also trust the Calico pod CIDR for Traefik forwarded headers ([95502ba](https://github.com/posit-dev/ptd/commit/95502baa3846812dbde6b036cf749270932762ec))
* **helm:** enable Grafana proxy auth only behind forward-auth ([a7dee39](https://github.com/posit-dev/ptd/commit/a7dee39fe5a1d69584ecfa3d6188ab373fe5de9f))
* **helm:** skip an empty VPC CIDR in Traefik trustedIPs ([8d27373](https://github.com/posit-dev/ptd/commit/8d27373aa050f5cf7aa2ef3885e9f2ad5ae6a780))
* **helm:** trust ALB forwarded headers on AWS workload Traefik ([850b74a](https://github.com/posit-dev/ptd/commit/850b74a2b075d4bfd6f7aef5a7df019d73beb157))

## [1.46.1](https://github.com/posit-dev/ptd/compare/v1.46.0...v1.46.1) (2026-12-09)


### Bug Fixes

* gate Grafana ingress forward-auth annotation on site opt-in ([3caa49c](https://github.com/posit-dev/ptd/commit/3caa49c303f879580265190400937931a1067cef))

# [1.46.0](https://github.com/posit-dev/ptd/compare/v1.45.3...v1.46.0) (2026-11-25)


### Features

* **alloy:** ship Kubernetes events to in-cluster Loki ([be368d2](https://github.com/posit-dev/ptd/commit/be368d2498233ec6f5922b5177f2faa9fd7b2689))

## [1.45.3](https://github.com/posit-dev/ptd/compare/v1.45.2...v1.45.3) (2026-11-23)


### Bug Fixes

* **deps:** bump Go to 1.26.10, otel to v1.47.0, grpc-gateway to v2.32.0 ([58ed43a](https://github.com/posit-dev/ptd/commit/58ed43ac405d40f95c122359a8459513d67a0e54))

## [1.45.2](https://github.com/posit-dev/ptd/compare/v1.45.1...v1.45.2) (2026-10-29)


### Bug Fixes

* disable ECS version consistency on Tailscale subnet router ([c689a98](https://github.com/posit-dev/ptd/commit/c689a9840507e960e6c77b80ea9899fe55d27c95))

## [1.45.1](https://github.com/posit-dev/ptd/compare/v1.45.0...v1.45.1) (2026-10-28)


### Bug Fixes

* restore helpers.OIDCThumbprint ([b3a4033](https://github.com/posit-dev/ptd/commit/b3a403396d596ab2de7f14ea4ad3aa04e649d549))

# [1.45.0](https://github.com/posit-dev/ptd/compare/v1.44.0...v1.45.0) (2026-10-20)


### Features

* **karpenter:** add optional overprovisioning_image to node pools ([1cd53c9](https://github.com/posit-dev/ptd/commit/1cd53c9d5f9ef93255f2f3b6e67ddda76c93b4f6))

# [1.44.0](https://github.com/posit-dev/ptd/compare/v1.43.1...v1.44.0) (2026-09-25)


### Features

* **azure:** make Postgres Flexible Server version configurable via postgres_version ([8eb1030](https://github.com/posit-dev/ptd/commit/8eb1030fb41ad1f17ca82922b90fdce3d892e3bb))

## [1.43.1](https://github.com/posit-dev/ptd/compare/v1.43.0...v1.43.1) (2026-09-23)


### Bug Fixes

* **aks:** cordon undrainable nodes instead of failing pool upgrades ([3fbe9b1](https://github.com/posit-dev/ptd/commit/3fbe9b1122106086d4900344a92a9233f66f621f))

# [1.43.0](https://github.com/posit-dev/ptd/compare/v1.42.1...v1.43.0) (2026-09-18)


### Bug Fixes

* **traefik:** deduplicate the control-room prometheus metrics flag ([337ca89](https://github.com/posit-dev/ptd/commit/337ca89aac434461e542ad4af96199a9170de5f0))


### Features

* **cluster:** add a PodDisruptionBudget to the control-room Traefik ([7432f75](https://github.com/posit-dev/ptd/commit/7432f75dd0613b3e00eb3d9f142268f171beebcb))
* **traefik:** bump to chart 41.6.0 (Traefik v3.7.13) ([3253763](https://github.com/posit-dev/ptd/commit/3253763a9312e7b3ac37731d92657ef29e6290f9))
* **traefik:** manage the CRDs as Pulumi resources ([72238e8](https://github.com/posit-dev/ptd/commit/72238e8630d0cdebb76f3fb2e2b19aa466fe655b))

## [1.42.1](https://github.com/posit-dev/ptd/compare/v1.42.0...v1.42.1) (2026-09-02)


### Bug Fixes

* **deps:** bump Go to 1.26.6 for stdlib security fixes ([501bed0](https://github.com/posit-dev/ptd/commit/501bed04093a7c244979f3ae490debe85f5dee31))
* **deps:** bump golang.org/x deps to clear Snyk advisories ([c1bcbbe](https://github.com/posit-dev/ptd/commit/c1bcbbe8b6a7c2f343e11dbf9813395ca17ab5e2))
* **deps:** bump google.golang.org/grpc to v1.83.2 ([e20d6f9](https://github.com/posit-dev/ptd/commit/e20d6f9ef97ec08c1a955742865122bb022ec052)), closes [hi#severity](https://github.com/hi/issues/severity)
* **deps:** bump klauspost/compress in the example custom step ([83e1f00](https://github.com/posit-dev/ptd/commit/83e1f0083a6bf4b4d98166936a8335c99922f684))

# [1.42.0](https://github.com/posit-dev/ptd/compare/v1.41.1...v1.42.0) (2026-08-12)


### Features

* **azure:** pin TLS 1.2 and HTTPS-only on state storage account ([ea28ad7](https://github.com/posit-dev/ptd/commit/ea28ad7be81dd48021cc25110744524b2a27fd93))

## [1.41.1](https://github.com/posit-dev/ptd/compare/v1.41.0...v1.41.1) (2026-08-07)


### Bug Fixes

* **eks:** bound csi-node-driver and correct the calico-node CPU rationale ([1dba167](https://github.com/posit-dev/ptd/commit/1dba1676277f8afd77ab693c156121ce779e5407))
* **eks:** set resource requests/limits for Calico/Tigera components ([6fa81e6](https://github.com/posit-dev/ptd/commit/6fa81e6bc8d6e141289be7442bb6a09b7f0fd98c))
* **eks:** size Calico memory bounds from measured usage ([33f64e2](https://github.com/posit-dev/ptd/commit/33f64e2696c53308a15336d5cec4eaa753a785b2))

# [1.41.0](https://github.com/posit-dev/ptd/compare/v1.40.2...v1.41.0) (2026-08-07)


### Bug Fixes

* **azure:** address PR review comments ([bcaffbe](https://github.com/posit-dev/ptd/commit/bcaffbebb264445f61978f352910316611880e4d))
* **azure:** address PR review feedback ([7490356](https://github.com/posit-dev/ptd/commit/7490356040b9505893b8ae5763f7a93a6a06ebc5))
* **azure:** gate site secret rename behind external_secrets_enabled ([0145f64](https://github.com/posit-dev/ptd/commit/0145f642ea61a3303ebca9207c1fe710a693c65f))
* **azure:** retain External Secrets CRDs on rollback ([ff11f22](https://github.com/posit-dev/ptd/commit/ff11f22412ff34f188b431876aff9c36e5d1d066))
* **azure:** use creationPolicy Orphan for site ExternalSecret ([80d69b9](https://github.com/posit-dev/ptd/commit/80d69b93ef4f60f3a436c6b826851c0d346c052b))


### Features

* **azure:** generate per-site ExternalSecret from Key Vault ([f9108d9](https://github.com/posit-dev/ptd/commit/f9108d96376fcc8d5bde23a2e7a6283023bf954f))
* **azure:** name bootstrap site secrets <compound>-<site>-<field> ([f28174c](https://github.com/posit-dev/ptd/commit/f28174c1d245ccfb473c391f13372e48f3458b76))
* **azure:** preserve empty token keys in site ExternalSecret ([f767cf6](https://github.com/posit-dev/ptd/commit/f767cf683efe5042d5db07be936ccf316b870ad6))
* **azure:** sync Key Vault to AKS via External Secrets Operator ([b1f2d59](https://github.com/posit-dev/ptd/commit/b1f2d59cbe4524f151081d38898c5764c97f6c42))

## [1.40.2](https://github.com/posit-dev/ptd/compare/v1.40.1...v1.40.2) (2026-07-29)


### Bug Fixes

* **helm:** gate Alloy mimir-auth secret and mount on control room ([9037d0e](https://github.com/posit-dev/ptd/commit/9037d0e9d0fd3e34aa1a4c7d4e140a10b19d880f))
* **helm:** skip mimir secret lookup when there is no control room ([893ad19](https://github.com/posit-dev/ptd/commit/893ad19ed78121ac5f0636c9fc8e8784f28a9d0f))

## [1.40.1](https://github.com/posit-dev/ptd/compare/v1.40.0...v1.40.1) (2026-07-23)


### Bug Fixes

* **control-room:** drop bogus LBC image tag and CR IAM permissions boundary ([e986fc3](https://github.com/posit-dev/ptd/commit/e986fc3176f7c1921fc7f4cf0f53649439bd225f))

# [1.40.0](https://github.com/posit-dev/ptd/compare/v1.39.1...v1.40.0) (2026-07-17)


### Bug Fixes

* **aws:** warn when refresh can't read config; clarify ignore_tags config lifecycle ([eff9888](https://github.com/posit-dev/ptd/commit/eff9888e2968d18a86edfcad5274747d9e3c1b3b)), closes [pulumi/pulumi#13860](https://github.com/pulumi/pulumi/issues/13860)


### Features

* **aws:** add ignore_tags to preserve customer-applied resource tags ([c0ae44d](https://github.com/posit-dev/ptd/commit/c0ae44de3635c1022502d9366d6daea257c25702)), closes [pulumi/pulumi#13860](https://github.com/pulumi/pulumi/issues/13860)

## [1.39.1](https://github.com/posit-dev/ptd/compare/v1.39.0...v1.39.1) (2026-07-17)


### Bug Fixes

* **azure:** external-dns extraArgs must be a list, not a map ([099af64](https://github.com/posit-dev/ptd/commit/099af64f838ade04c60120d338756fbae0eb823d))

# [1.39.0](https://github.com/posit-dev/ptd/compare/v1.38.1...v1.39.0) (2026-07-17)


### Features

* **azure:** support multiple TLS secrets on Traefik site ingress ([d0de1ef](https://github.com/posit-dev/ptd/commit/d0de1ef87923d333bf18c78a57ac7f0ce17f2c94))

## [1.38.1](https://github.com/posit-dev/ptd/compare/v1.38.0...v1.38.1) (2026-07-16)


### Bug Fixes

* **azure:** poll for bastion tunnel port instead of one-shot check ([1040c4b](https://github.com/posit-dev/ptd/commit/1040c4b6dd1a9158d103f321d14184754a14e4a6))

# [1.38.0](https://github.com/posit-dev/ptd/compare/v1.37.3...v1.38.0) (2026-07-16)


### Features

* **infra:** allow labeling system nodes with posit.team/node-role=system ([70ec09c](https://github.com/posit-dev/ptd/commit/70ec09cd1fdb4e96302753b338d812caea640367))

## [1.37.3](https://github.com/posit-dev/ptd/compare/v1.37.2...v1.37.3) (2026-07-15)


### Bug Fixes

* align review config with claude-code-action's documented pattern ([02a9e26](https://github.com/posit-dev/ptd/commit/02a9e2656fae903642813c3f2a78d10faecc7ab9))
* **clusters:** pin helm-controller klipper-helm job image ([fd8e217](https://github.com/posit-dev/ptd/commit/fd8e217fa08a0336ccb6d98c14685f27b2a0b81f))
* set track_progress so the review actually posts ([7cb0ef4](https://github.com/posit-dev/ptd/commit/7cb0ef44a81100f5e49f87c8c9b7690c315c2de2))
* skip auto-review on draft PRs ([c38604f](https://github.com/posit-dev/ptd/commit/c38604fd98ee6a56df3a1014ca43bfdff515eafe))

## [1.37.2](https://github.com/posit-dev/ptd/compare/v1.37.1...v1.37.2) (2026-07-10)


### Bug Fixes

* **alerts:** apply volume attribution to all netapp rules; stop NLB NoData pages ([4b083dd](https://github.com/posit-dev/ptd/commit/4b083dd37d5d7fd98b96aed2bdc011d34f9f94c2))
* **alerts:** make NetApp throughput rule volume-attributable and burst-tolerant ([a607b1f](https://github.com/posit-dev/ptd/commit/a607b1ff30c45ca42ddffba39eec6f85b0a6e7d5))
* **alerts:** scrape NetApp throughput metric and add cluster-attributable silent alert ([98d05f5](https://github.com/posit-dev/ptd/commit/98d05f5a08ef2a8c337ff57e4c71ee4a688f47ca))
* **alerts:** windowed baseline for netapp silent detection (not point-offset) ([36944b8](https://github.com/posit-dev/ptd/commit/36944b8a1448c575abd33db6270123e1234f2579))
* trigger review on ready_for_review + allow Read/Glob/Grep ([37d12cb](https://github.com/posit-dev/ptd/commit/37d12cb77ee4e0f92827c981f9675f3bfb373c65))
* use tool denylist instead of allowlist so review posts ([01f629d](https://github.com/posit-dev/ptd/commit/01f629df608f33426cdbc1d22c959c52de9d01b6))

## [1.37.1](https://github.com/posit-dev/ptd/compare/v1.37.0...v1.37.1) (2026-07-09)


### Bug Fixes

* default team-operator chart to v1.29.0 ([e83f02d](https://github.com/posit-dev/ptd/commit/e83f02d10b031b8814bc732c81e456ba67229738))

# [1.37.0](https://github.com/posit-dev/ptd/compare/v1.36.3...v1.37.0) (2026-07-09)


### Features

* **traefik:** make workload ingress highly available and Burstable ([8acd581](https://github.com/posit-dev/ptd/commit/8acd581960dec0aa1f13f3b46da47a0a1cf13bfa))

## [1.36.3](https://github.com/posit-dev/ptd/compare/v1.36.2...v1.36.3) (2026-07-09)


### Bug Fixes

* **eks:** ignore serviceAccountRoleArn on CSI-driver addons ([8b27364](https://github.com/posit-dev/ptd/commit/8b2736459bb2febb4b967ecd5a8b47e982111c9d)), closes [terraform-provider-aws#19402](https://github.com/terraform-provider-aws/issues/19402)

## [1.36.2](https://github.com/posit-dev/ptd/compare/v1.36.1...v1.36.2) (2026-07-09)


### Bug Fixes

* **aks:** use stable far-future force-upgrade expiry to stop perpetual diff ([9bd4e0e](https://github.com/posit-dev/ptd/commit/9bd4e0e58a01592627c652b693f2f310d12b253e))

## [1.36.1](https://github.com/posit-dev/ptd/compare/v1.36.0...v1.36.1) (2026-07-08)


### Bug Fixes

* **aks:** restore user node pool SecurityProfile and drop conflicting powerState ignore ([41d66ce](https://github.com/posit-dev/ptd/commit/41d66cedd0a871771447d39b78bcf1ff2a496913))
* **aks:** use typed AgentPoolSSHAccess constant for SshAccess ([0ae84fc](https://github.com/posit-dev/ptd/commit/0ae84fc1e69d65749c193b1ff04e3871f2a30a48))

# [1.36.0](https://github.com/posit-dev/ptd/compare/v1.35.2...v1.36.0) (2026-07-08)


### Bug Fixes

* **alerts:** add deleteRules entry and opsgenie label for launcher_pod_pending ([5572b9d](https://github.com/posit-dev/ptd/commit/5572b9df8f9d9729f11d66a695f806b7ea8dadb0))


### Features

* **alerts:** add Launcher Pod Pending alert for stuck session/content pods ([aaf14fd](https://github.com/posit-dev/ptd/commit/aaf14fd3cf969d63670091642f8c85dd898017ea))

## [1.35.2](https://github.com/posit-dev/ptd/compare/v1.35.1...v1.35.2) (2026-07-06)


### Bug Fixes

* **lib:** bump pdfcpu to v0.13.0 to remediate uncontrolled-recursion advisories ([aefb2a3](https://github.com/posit-dev/ptd/commit/aefb2a30309d41fcb7f661e71924326ce4eea4a2)), closes [Hi#severity](https://github.com/Hi/issues/severity)

## [1.35.1](https://github.com/posit-dev/ptd/compare/v1.35.0...v1.35.1) (2026-07-01)


### Bug Fixes

* resolve kubernetes step alias to eks/aks in workon ([983c0b1](https://github.com/posit-dev/ptd/commit/983c0b1009f73769151c0ae88740016104e173dc))

# [1.35.0](https://github.com/posit-dev/ptd/compare/v1.34.2...v1.35.0) (2026-06-29)


### Bug Fixes

* address runbook review comments ([3afbb77](https://github.com/posit-dev/ptd/commit/3afbb774edb2562f6149852b7c505e0be9af7a51))
* correct DR runbook assumptions, remove redundant --dry-run ([86a723d](https://github.com/posit-dev/ptd/commit/86a723d1ed68c588ed820fb8576d9bccf4ea2c9b))
* **eject:** use real cluster names in operational runbooks ([14d56ea](https://github.com/posit-dev/ptd/commit/14d56eac5da51db4f04ecd83c1a16305434f3c61))
* wire up ClusterName, sort sites, sanitize Azure resource group ([b98318d](https://github.com/posit-dev/ptd/commit/b98318de7f4c62475120906852a75a17128c098c))


### Features

* generate operational runbooks in eject bundle ([#218](https://github.com/posit-dev/ptd/issues/218)) ([5b38622](https://github.com/posit-dev/ptd/commit/5b38622aa5f87fdd06681d0de6cdaa2839513fbf))

## [1.34.2](https://github.com/posit-dev/ptd/compare/v1.34.1...v1.34.2) (2026-06-29)


### Bug Fixes

* **deps:** bump golang.org/x/image to v0.43.0 ([743cb7f](https://github.com/posit-dev/ptd/commit/743cb7f23a65249cabf553722f48cb88eb8f254f))

## [1.34.1](https://github.com/posit-dev/ptd/compare/v1.34.0...v1.34.1) (2026-06-26)


### Bug Fixes

* default team-operator chart to v1.27.1 ([fbe0026](https://github.com/posit-dev/ptd/commit/fbe0026297ac834405c59b8725e8145baa6b2cd0))

# [1.34.0](https://github.com/posit-dev/ptd/compare/v1.33.0...v1.34.0) (2026-06-26)


### Features

* **azure:** tag resource group with workload resource_tags on creation ([3eebad0](https://github.com/posit-dev/ptd/commit/3eebad0fe479dc65dc8653f6b38a71c62e969776))

# [1.33.0](https://github.com/posit-dev/ptd/compare/v1.32.3...v1.33.0) (2026-06-26)


### Bug Fixes

* address eject review comments ([b6fe798](https://github.com/posit-dev/ptd/commit/b6fe798e23fb03f875f44334e96390617240fd7d))
* derive mimir secret name from cluster name in handoff ([12a579d](https://github.com/posit-dev/ptd/commit/12a579d96d5048484c2c3e9476063892b2f47323))
* distinguish secret-not-found from permission errors in mimir cleanup ([23fa2ef](https://github.com/posit-dev/ptd/commit/23fa2ef2a1220e31a29cf313de29f257bac9ae83))
* expand allowedTools so Claude can read PR context ([2c97680](https://github.com/posit-dev/ptd/commit/2c97680b029fdc4ec5b5004c4bbe4ec8ce0da2b7))
* expand claude.yml allowedTools, add ANTHROPIC_DEFAULT_HAIKU_MODEL ([39b0c05](https://github.com/posit-dev/ptd/commit/39b0c052a44be36ed36e628d444b95a1c53a5039))
* persist eject-record before destructive config strip ([4f890c0](https://github.com/posit-dev/ptd/commit/4f890c0730223ed852a8ae7ebd03cdd91dbdb479))
* remove ANTHROPIC_DEFAULT_HAIKU_MODEL, not needed ([7be31a1](https://github.com/posit-dev/ptd/commit/7be31a18ce88111cbd4b8c758e9e4375f8901406))
* remove dead Bundle struct and check test WriteFile errors ([ecaaf70](https://github.com/posit-dev/ptd/commit/ecaaf703b4fa0e98939ec68d84f4d72fa74e1e03))
* write ptd.yaml and eject-record atomically ([0b33da2](https://github.com/posit-dev/ptd/commit/0b33da2a274f0e2a8acd54be2c8f93dae76c1c44))


### Features

* orchestrate eject with preflight checks, config strip, and Mimir cleanup ([779ba03](https://github.com/posit-dev/ptd/commit/779ba03421660fa776ec587d0cc9f8b45c256941)), closes [#248](https://github.com/posit-dev/ptd/issues/248)

## [1.32.3](https://github.com/posit-dev/ptd/compare/v1.32.2...v1.32.3) (2026-06-25)


### Bug Fixes

* grant pull-requests write permission so Claude can post reviews ([9b3988c](https://github.com/posit-dev/ptd/commit/9b3988c133a7756a7d4a027bf82adc233e7bd76f))
* **sites:** stop copying cloud resource tags onto Site k8s labels ([08c80d3](https://github.com/posit-dev/ptd/commit/08c80d3900741e884960ec3ed7fbd7c706dd83e7))

## [1.32.2](https://github.com/posit-dev/ptd/compare/v1.32.1...v1.32.2) (2026-06-24)


### Bug Fixes

* **azure:** resolve bastion NSG subnet from any agent pool profile ([8f6dd05](https://github.com/posit-dev/ptd/commit/8f6dd053b9a8dd76b6a9b10968bbfb4a907113fd))

## [1.32.1](https://github.com/posit-dev/ptd/compare/v1.32.0...v1.32.1) (2026-06-23)


### Bug Fixes

* correct Bedrock model ID to Sonnet 4.5 ([2c2a9ac](https://github.com/posit-dev/ptd/commit/2c2a9acff0b797f4f5117eea8350742a03bb7e25))
* use correct Sonnet 4.6 Bedrock inference profile ID ([f6812e4](https://github.com/posit-dev/ptd/commit/f6812e4658fd4782445f528ded88e4226dbfec02))

# [1.32.0](https://github.com/posit-dev/ptd/compare/v1.31.2...v1.32.0) (2026-06-18)


### Features

* **attestation:** exclude retired steps from attestation output ([1e817fa](https://github.com/posit-dev/ptd/commit/1e817fa3026469d5a494b2592d6e57fde3eeb5ba))

## [1.31.2](https://github.com/posit-dev/ptd/compare/v1.31.1...v1.31.2) (2026-06-16)


### Bug Fixes

* **alerts:** make RDS alerts identify the specific database ([2897125](https://github.com/posit-dev/ptd/commit/28971250839b34cb5d73d6aa89ba45df30f06ec4))

## [1.31.1](https://github.com/posit-dev/ptd/compare/v1.31.0...v1.31.1) (2026-06-04)


### Bug Fixes

* **ci:** repoint team-operator version bump at Go default ([4ac73aa](https://github.com/posit-dev/ptd/commit/4ac73aae9196031a4b12c8619e5ead9168c4c85f)), closes [#237](https://github.com/posit-dev/ptd/issues/237)

# [1.31.0](https://github.com/posit-dev/ptd/compare/v1.30.0...v1.31.0) (2026-06-03)


### Bug Fixes

* adopt Azure persistent resources faithfully (tags, protect, subnets, bastion) ([485c30b](https://github.com/posit-dev/ptd/commit/485c30b057d11a615b627952646f705d4518cde1))
* adopt existing VPC subnets and private zones in persistent (AWS) ([eb6b4a2](https://github.com/posit-dev/ptd/commit/eb6b4a29ed4c95053e96f08ef6788503bc90fa8a))
* ignore PrivateEndpoint subnet churn on azure-native provider upgrade ([bca5bd0](https://github.com/posit-dev/ptd/commit/bca5bd052d1e915f91b3ad5e844ee32b339751a3))
* pin NetApp export-policy defaults to stop azure-native upgrade churn ([47a5be2](https://github.com/posit-dev/ptd/commit/47a5be25fdfd5a577a2e581193839e130bc236f5))
* stop Azure persistent churn on DB admin secret and bastion NIC subnet ([a5ea7d3](https://github.com/posit-dev/ptd/commit/a5ea7d3231a28668c48ad15f5a082012834f9fdf))


### Features

* migrate persistent step from Python to inline Go Pulumi ([b0137c6](https://github.com/posit-dev/ptd/commit/b0137c6ab8d9e13c90f7a84f209169342f929490))

# [1.30.0](https://github.com/posit-dev/ptd/compare/v1.29.0...v1.30.0) (2026-06-02)


### Features

* **karpenter:** add IAM permissions required for Karpenter 1.7–1.12 ([01258c0](https://github.com/posit-dev/ptd/commit/01258c09384938bd13c45176c17c32aa031e36c7))

# [1.29.0](https://github.com/posit-dev/ptd/compare/v1.28.3...v1.29.0) (2026-05-30)


### Features

* port workspaces step and AWSVpc to inline Go ([4674c7b](https://github.com/posit-dev/ptd/commit/4674c7bb8441bd4392f2b2b83705d2351db46d5f))

## [1.28.3](https://github.com/posit-dev/ptd/compare/v1.28.2...v1.28.3) (2026-05-28)


### Bug Fixes

* **proxy:** use OR-semantics for dual-PID IsRunning ([69d3823](https://github.com/posit-dev/ptd/commit/69d3823307311173c582f42b90b5ed70a84bbcd8))

## [1.28.2](https://github.com/posit-dev/ptd/compare/v1.28.1...v1.28.2) (2026-05-26)


### Bug Fixes

* align attestation domainPrefix defaults with team-operator CRD ([d7b3258](https://github.com/posit-dev/ptd/commit/d7b32589462c22ebbfc69b75c805c65d2012c90e))

## [1.28.1](https://github.com/posit-dev/ptd/compare/v1.28.0...v1.28.1) (2026-05-26)


### Bug Fixes

* rm -f stale az entry before writing wrapper ([be35ebb](https://github.com/posit-dev/ptd/commit/be35ebba21bcb1e856d65ed635208e2a7b62e01e))
* use azurecli login for AKS kubeconfig and fix az symlink in symlink-binaries ([ed40c19](https://github.com/posit-dev/ptd/commit/ed40c19bfccce0fe214df660ba4cfd426a840170))

# [1.28.0](https://github.com/posit-dev/ptd/compare/v1.27.4...v1.28.0) (2026-05-26)


### Features

* default secrets-store CSI to EKS addon and adopt CRDs cleanly ([ea85a98](https://github.com/posit-dev/ptd/commit/ea85a982867b5758a935dff34fc7008f225b2c76))

## [1.27.4](https://github.com/posit-dev/ptd/compare/v1.27.3...v1.27.4) (2026-05-21)


### Bug Fixes

* keep control room EKS nodegroup launch template default version in sync ([c101d90](https://github.com/posit-dev/ptd/commit/c101d903f2a221acc8c909925d7d25ad8939681e))

## [1.27.3](https://github.com/posit-dev/ptd/compare/v1.27.2...v1.27.3) (2026-05-20)


### Bug Fixes

* keep EKS nodegroup launch template default version in sync ([c910a1e](https://github.com/posit-dev/ptd/commit/c910a1e25c05a80bbd5932849b4114c50958f89e))

## [1.27.2](https://github.com/posit-dev/ptd/compare/v1.27.1...v1.27.2) (2026-05-05)


### Bug Fixes

* tune Azure NetApp workbench-shared volumes and enable backup enforcement ([9cefeac](https://github.com/posit-dev/ptd/commit/9cefeac544cced276a8a563c0a9a7d35e6091dbc))

## [1.27.1](https://github.com/posit-dev/ptd/compare/v1.27.0...v1.27.1) (2026-04-30)


### Bug Fixes

* configure metrics-server for EKS host networking ([f7aef61](https://github.com/posit-dev/ptd/commit/f7aef61291b71ee8970f32e9f42b1eb9796ee6a4))


### Reverts

* remove unneeded metrics-server values from control room path ([e4790ac](https://github.com/posit-dev/ptd/commit/e4790acd12afd172b9fdb2d1ae287463332c24d6))

# [1.27.0](https://github.com/posit-dev/ptd/compare/v1.26.6...v1.27.0) (2026-04-29)


### Bug Fixes

* address review feedback on NetApp backup PR ([68ae95b](https://github.com/posit-dev/ptd/commit/68ae95b571f72522748cead25ccaca7291e26f32))


### Features

* add snapshot and backup protection to Azure NetApp volumes ([27e90a6](https://github.com/posit-dev/ptd/commit/27e90a65e752af6415c65fb8e4520ecfbc10859a))

## [1.26.6](https://github.com/posit-dev/ptd/compare/v1.26.5...v1.26.6) (2026-04-28)


### Bug Fixes

* add CPU limits to Mimir store-gateway and Traefik ([09ba466](https://github.com/posit-dev/ptd/commit/09ba4661aa907522595b7b01a58a456750332335))

## [1.26.5](https://github.com/posit-dev/ptd/compare/v1.26.4...v1.26.5) (2026-04-24)


### Bug Fixes

* default Karpenter NodePool weight to 100 when unset ([8f2de5e](https://github.com/posit-dev/ptd/commit/8f2de5ec66f9c4320c6617f8c5ae5e003f75f0ce))

## [1.26.4](https://github.com/posit-dev/ptd/compare/v1.26.3...v1.26.4) (2026-04-24)


### Bug Fixes

* **clusters-azure:** use corev1.NewConfigMapPatch for CoreDNS forwarding ConfigMap ([d3f5297](https://github.com/posit-dev/ptd/commit/d3f529726353ff6936db4a682493124d34d53b5c))

## [1.26.3](https://github.com/posit-dev/ptd/compare/v1.26.2...v1.26.3) (2026-04-24)


### Bug Fixes

* **azure:** use per-site domains for Traefik Ingress generation ([97c8c8b](https://github.com/posit-dev/ptd/commit/97c8c8b1190c1ae1d0e8390c1f1a33ca70969e44))

## [1.26.2](https://github.com/posit-dev/ptd/compare/v1.26.1...v1.26.2) (2026-04-22)


### Bug Fixes

* remove min node count for azure user pools ([0c7f4fb](https://github.com/posit-dev/ptd/commit/0c7f4fb5c7825fcf51ae254dcdb57aaec2e70c51))

## [1.26.1](https://github.com/posit-dev/ptd/compare/v1.26.0...v1.26.1) (2026-04-22)


### Bug Fixes

* default public_load_balancer to true (internet-facing) matching Python ([340fa4e](https://github.com/posit-dev/ptd/commit/340fa4ebf074478577ea1cae85b5b41252e6af42))
* fetch Karpenter subnet/SG IDs from EKS cluster VPC config ([d64ee3b](https://github.com/posit-dev/ptd/commit/d64ee3bd3f6f6f7835f183bdca2220a1e3ae6c13))
* match Python output details for Traefik ingress and Alloy values ([de10b28](https://github.com/posit-dev/ptd/commit/de10b2858bbd7f7d9f2b8e086da30bf2a5f57048))
* remove EnableServerSideApply from k8s provider (not set in other migrated steps) ([f103837](https://github.com/posit-dev/ptd/commit/f1038377041c5a3f36900ab8eb02c366484e787b))
* restore Alloy cluster label and k8s provider settings from Python ([66b3e57](https://github.com/posit-dev/ptd/commit/66b3e579ea1877c718e9867dea4e4f3bcc4e9b65))
* retain Python naming conventions in AWS helm step migration ([39fdcb6](https://github.com/posit-dev/ptd/commit/39fdcb6e69c78c6d70bedfac2a6e13256957e4dc))
* synthesize session taint in overprovisioning tolerations matching NodePool logic ([3ca8f49](https://github.com/posit-dev/ptd/commit/3ca8f499bb75acd297e8152835449c032851fc33))
* use deterministic workload port instead of hardcoded 1080 for proxy ([99dfe02](https://github.com/posit-dev/ptd/commit/99dfe0282d16666c2047ade1ec46ed31203c4844))


### Reverts

* restore pulumi-kubernetes SDK to v4.21.1 to keep Azure provider stable ([51b33c0](https://github.com/posit-dev/ptd/commit/51b33c0710064aafa6fcd3510d96b8d70cd39ea4))

# [1.26.0](https://github.com/posit-dev/ptd/compare/v1.25.1...v1.26.0) (2026-04-21)


### Bug Fixes

* **proxy:** kill surviving processes when pruning stale registry entries ([2793946](https://github.com/posit-dev/ptd/commit/27939467b50f5d54195969686023e50cc3e8a9cf))
* **proxy:** replace hardcoded port 1080 in all steps with WorkloadPort ([01869e7](https://github.com/posit-dev/ptd/commit/01869e7e5201bd8cd301bbd65ba701e4a10f084a))
* **proxy:** replace hardcoded port 1080 in Python Pulumi code and remove dead Go fallbacks ([8d4a3be](https://github.com/posit-dev/ptd/commit/8d4a3be8fb8acc9dfad53e65919f7ae399104ec9))
* **proxy:** set ALL_PROXY in helm step and update docs for new port behavior ([ddbb595](https://github.com/posit-dev/ptd/commit/ddbb595081b5892cb6e717b5f1e89a660cbc5ac5))
* **proxy:** thread proxy port through SetupKubeConfig so kubeconfig uses the correct SOCKS5 port ([77f1c0f](https://github.com/posit-dev/ptd/commit/77f1c0fde4fdc851996580b01db2e62227b755b4))
* **proxy:** use context.Background() in daemon mode so subprocess survives ptd exit ([a2ec568](https://github.com/posit-dev/ptd/commit/a2ec568a9a7bc025bb707749a58c0bcd123e6212))


### Features

* **proxy:** add locked registry, deterministic ports, and new management commands ([d28ee37](https://github.com/posit-dev/ptd/commit/d28ee370407a37c7c6a46ab7b45920e6321e8aad))

## [1.25.1](https://github.com/posit-dev/ptd/compare/v1.25.0...v1.25.1) (2026-04-21)


### Bug Fixes

* add dual aliases for AWS provider, AlloyConfig ConfigMap, and mimir-auth Secret ([2dcd6a7](https://github.com/posit-dev/ptd/commit/2dcd6a7c6f3b6098eef2939d564ccb430dfa991f))
* correct Alloy ConfigMap alias and YAML indentation in helm chart CRs ([5c01ca9](https://github.com/posit-dev/ptd/commit/5c01ca9423a88c0c1ab225152eae9da0cb14d230))
* correct Alloy ConfigMap Pulumi alias to include AlloyConfig parent type ([d3f16b4](https://github.com/posit-dev/ptd/commit/d3f16b42ca873ad5fa9ed92bf2ff1a150af08412))
* mainDomain should use site named "main", not first alphabetically ([4715421](https://github.com/posit-dev/ptd/commit/4715421e3823623dcc5ce386a86efa337cb70c13))
* use yaml.v2 for Traefik and Karpenter values, harden alias URNs and error handling ([a33cb77](https://github.com/posit-dev/ptd/commit/a33cb77125c37600c24c826ef33cd8ade2975c68))
* use yaml.v2 in marshalYAML and correct Azure helm diffs vs Python state ([0e50fc1](https://github.com/posit-dev/ptd/commit/0e50fc1ee20b6510a1b9105d6c27c6ead4c21177))

# [1.25.0](https://github.com/posit-dev/ptd/compare/v1.24.0...v1.25.0) (2026-04-21)


### Features

* add unit tests for handoff helpers and fix resource categorization ([0be41ce](https://github.com/posit-dev/ptd/commit/0be41ce97d5d88bf041e6101ed9fca4ddc0621e3))
* generate eject handoff PDF and markdown document ([0a67c38](https://github.com/posit-dev/ptd/commit/0a67c386f156e599e8fca511fa81d3f953671f5a)), closes [#216](https://github.com/posit-dev/ptd/issues/216)

# [1.24.0](https://github.com/posit-dev/ptd/compare/v1.23.0...v1.24.0) (2026-04-17)


### Bug Fixes

* conditionally emit control_room remote_write when control_room_domain is set ([951a412](https://github.com/posit-dev/ptd/commit/951a41279ac1e0d7e39950bffb4bbbf64d92cbc1)), closes [#252](https://github.com/posit-dev/ptd/issues/252)


### Features

* add Azure nvidia device plugin helm deployment ([c1ed84d](https://github.com/posit-dev/ptd/commit/c1ed84dc2fa84ab1ac1ffe3738985d3091e3a322))

# [1.23.0](https://github.com/posit-dev/ptd/compare/v1.22.1...v1.23.0) (2026-04-17)


### Features

* mirror nvidia device plugin for azure ([f09c491](https://github.com/posit-dev/ptd/commit/f09c49164196a70ef752e928a790f31fcd24e9b0))

## [1.22.1](https://github.com/posit-dev/ptd/compare/v1.22.0...v1.22.1) (2026-04-17)


### Bug Fixes

* **proxy:** kill subprocess group on stop to avoid Azure tunnel orphan ([1c40215](https://github.com/posit-dev/ptd/commit/1c40215c89dd015e411f03ae193142acd4d58ccc))

# [1.22.0](https://github.com/posit-dev/ptd/compare/v1.21.0...v1.22.0) (2026-04-17)


### Features

* add automation for assigning aks rbac role ([0f3a5df](https://github.com/posit-dev/ptd/commit/0f3a5df60004fbc067edbf70648e0e6e5913bc08))

# [1.21.0](https://github.com/posit-dev/ptd/compare/v1.20.0...v1.21.0) (2026-04-16)


### Bug Fixes

* code review suggestions ([e21cb06](https://github.com/posit-dev/ptd/commit/e21cb06ef6b5015e4624b47b692f82629abc091d))


### Features

* **eject:** add metadata.json, README, and config copy to bundle ([9d495b5](https://github.com/posit-dev/ptd/commit/9d495b58f4bf5c9a7506d930c67910acabfda483)), closes [#219](https://github.com/posit-dev/ptd/issues/219)

# [1.20.0](https://github.com/posit-dev/ptd/compare/v1.19.0...v1.20.0) (2026-04-16)


### Bug Fixes

* make snapshot dynamic, handle numeric IDs, add edge case tests ([84768b8](https://github.com/posit-dev/ptd/commit/84768b8fb439b107558283284a5899d4c80267ad))


### Features

* add config strip and snapshot for eject severance ([9d931b0](https://github.com/posit-dev/ptd/commit/9d931b0af3e696d4bc9fca2a0a74dda11103246d))

# [1.19.0](https://github.com/posit-dev/ptd/compare/v1.18.0...v1.19.0) (2026-04-16)


### Features

* conditionally include control room remote_write in Alloy config ([9a141df](https://github.com/posit-dev/ptd/commit/9a141dfafa66525839cd578f8d67ae3ff80fc2ef))

# [1.18.0](https://github.com/posit-dev/ptd/compare/v1.17.0...v1.18.0) (2026-04-16)


### Features

* add IAM trust removal runbook for eject bundle ([09fd47e](https://github.com/posit-dev/ptd/commit/09fd47ecb2d62c0ec2772563dfa1b99849f7f66c))
* add re-adopt runbook generator for eject bundle ([9986433](https://github.com/posit-dev/ptd/commit/99864332054da0185dfa0ebc3922078ddea29280))
* add RemoveWorkloadMimirPassword for eject severance ([5cafed5](https://github.com/posit-dev/ptd/commit/5cafed59643084cebb315f820696e3a2832e0242))
* cloud-specific access removal runbooks, wire into eject ([e544235](https://github.com/posit-dev/ptd/commit/e544235431e3bacc43a2aaf78ee84dc6ad794d05))
* tolerate nil control room target in ensure steps ([bc3e99a](https://github.com/posit-dev/ptd/commit/bc3e99af1d0b07acacd953f964bac65fa3bb104d))

# [1.17.0](https://github.com/posit-dev/ptd/compare/v1.16.0...v1.17.0) (2026-04-15)


### Bug Fixes

* **clusters:** address PR review — feature gaps and deduplication ([619227e](https://github.com/posit-dev/ptd/commit/619227ec573e883864cf23aaea0628518c628800))


### Features

* rewrite clusters step in Go, retire Python implementation ([1da055e](https://github.com/posit-dev/ptd/commit/1da055e22d17fb592aaf6ba2369ae33949b9b52d))

# [1.16.0](https://github.com/posit-dev/ptd/compare/v1.15.0...v1.16.0) (2026-04-15)


### Bug Fixes

* **justfile:** make codesign conditional on macOS to fix Linux CI ([3520692](https://github.com/posit-dev/ptd/commit/352069291c63034d0c5c05be7131e130fa8bd376))
* **sites:** use exec plugin kubeconfig to eliminate token-rotation state diffs ([6a815e3](https://github.com/posit-dev/ptd/commit/6a815e3124ae47154cc4a4c103eec2cc67f8eb21))


### Features

* add Claude auto-review and PR assistant workflows ([ac2d4b7](https://github.com/posit-dev/ptd/commit/ac2d4b7cb6151baca1c3ac104507608403a49f49))

# [1.15.0](https://github.com/posit-dev/ptd/compare/v1.14.0...v1.15.0) (2026-04-14)


### Bug Fixes

* drop mimir from workload purpose string, hoist siteSecretFields ([c6a4913](https://github.com/posit-dev/ptd/commit/c6a491379a770c28cd57fb8bf132221ea95ba67a))
* remove okta-oidc-client-creds from secret catalog ([7ad61c1](https://github.com/posit-dev/ptd/commit/7ad61c179cd4047b5d2e903fe06e24150bab32b1))


### Features

* enumerate secret references from known PTD conventions ([f75ab6c](https://github.com/posit-dev/ptd/commit/f75ab6c2c34cef3ca57b73cfe2b3190f87db916e)), closes [#215](https://github.com/posit-dev/ptd/issues/215)

# [1.14.0](https://github.com/posit-dev/ptd/compare/v1.13.0...v1.14.0) (2026-04-13)


### Features

* remove automated kustomize-to-Helm migration job from TeamOperator ([e0233b5](https://github.com/posit-dev/ptd/commit/e0233b5502a063a9b972a7b9f5573fc07690a923))

# [1.13.0](https://github.com/posit-dev/ptd/compare/v1.12.0...v1.13.0) (2026-04-13)


### Bug Fixes

* check out.Close() error in copyFile to catch flush failures ([ebd45c6](https://github.com/posit-dev/ptd/commit/ebd45c6c115738894c938eefe911a6b53d12d59e))
* sanitize file paths in config copy to resolve Snyk findings ([65d075f](https://github.com/posit-dev/ptd/commit/65d075f7a8eeee8da96c3073a25d76813b81db2c))


### Features

* copy workload config files to eject bundle ([7b69dc6](https://github.com/posit-dev/ptd/commit/7b69dc6c2397e7418a0199d288fa362f28ffa07d)), closes [#214](https://github.com/posit-dev/ptd/issues/214)

# [1.12.0](https://github.com/posit-dev/ptd/compare/v1.11.0...v1.12.0) (2026-04-13)


### Features

* enable Pulumi debug logging when -v flag is set ([f165a01](https://github.com/posit-dev/ptd/commit/f165a01878e75b6bc79dd4eeebec17e7b847d468))

# [1.11.0](https://github.com/posit-dev/ptd/compare/v1.10.0...v1.11.0) (2026-04-08)


### Features

* extract resource physical IDs from Pulumi state ([0bb4e32](https://github.com/posit-dev/ptd/commit/0bb4e32cbb96821bcb18597aad7843592139eb80)), closes [#212](https://github.com/posit-dev/ptd/issues/212)

# [1.10.0](https://github.com/posit-dev/ptd/compare/v1.9.0...v1.10.0) (2026-04-08)


### Features

* collect control room connection details for eject ([74f8d30](https://github.com/posit-dev/ptd/commit/74f8d30906d38f4e7074d969ae38bd687ee5aae9)), closes [#211](https://github.com/posit-dev/ptd/issues/211)

# [1.9.0](https://github.com/posit-dev/ptd/compare/v1.8.5...v1.9.0) (2026-04-08)


### Features

* scaffold ptd eject command ([b4584ae](https://github.com/posit-dev/ptd/commit/b4584ae011d8e2bdea05bdc48b7ad34b76814751)), closes [#210](https://github.com/posit-dev/ptd/issues/210)

## [1.8.5](https://github.com/posit-dev/ptd/compare/v1.8.4...v1.8.5) (2026-04-08)


### Bug Fixes

* add mutex to postgres config test mock to prevent data race ([4e32dc3](https://github.com/posit-dev/ptd/commit/4e32dc3e9a38d3c7b4de7a7422eb24b3be086392))

## [1.8.4](https://github.com/posit-dev/ptd/compare/v1.8.3...v1.8.4) (2026-04-08)


### Bug Fixes

* pin bastion AMI regex to kernel-6.18 variant ([57a7902](https://github.com/posit-dev/ptd/commit/57a79026aa240dfbcec55828c52dfa80facfce58))

## [1.8.3](https://github.com/posit-dev/ptd/compare/v1.8.2...v1.8.3) (2026-04-08)


### Bug Fixes

* use runtime.Caller instead of git rev-parse in test setup ([979ef52](https://github.com/posit-dev/ptd/commit/979ef52d5dd0dd5aeeba7699c59580c83a5c549a))

## [1.8.2](https://github.com/posit-dev/ptd/compare/v1.8.1...v1.8.2) (2026-04-07)


### Bug Fixes

* update uv.lock for pulumi-aws 6.78.0 ([805771a](https://github.com/posit-dev/ptd/commit/805771a4301ca2468fef2a539cdf4dc0bdc64e89))
* upgrade pulumi-aws and pass force_update_version to both Cluster and NodeGroup ([128f232](https://github.com/posit-dev/ptd/commit/128f232f7f236e5346ff90a85d59f72e32fb6097))

## [1.8.1](https://github.com/posit-dev/ptd/compare/v1.8.0...v1.8.1) (2026-04-07)


### Bug Fixes

* use runtime.Caller instead of git rev-parse in test setup ([69edc7a](https://github.com/posit-dev/ptd/commit/69edc7abbd19f46b6fc996352d810e1a8e4d6915))

# [1.8.0](https://github.com/posit-dev/ptd/compare/v1.7.1...v1.8.0) (2026-04-06)


### Bug Fixes

* adopt existing FelixConfiguration before Helm manages it ([063b26e](https://github.com/posit-dev/ptd/commit/063b26e1fb7c6630c50da6f2a55b9f4ba737c6ab))
* dataclass inheritance ordering and ruff FBT lint errors ([a496abe](https://github.com/posit-dev/ptd/commit/a496abe4a6eb2fc0ec04979bb0103fd1b1fcb4b3))
* drop Nftables dataplane and CRD patch, stay on Iptables ([70b5d6c](https://github.com/posit-dev/ptd/commit/70b5d6c08948c4b31f4ab1154b7e266e219cfb8b))
* force NFT iptables backend for Calico on AL2023 ([8da6d66](https://github.com/posit-dev/ptd/commit/8da6d66a8e7677003d45ff0a2c193be9e744fda4))
* patch Installation CR to enforce Calico CNI on EKS ([5fc673e](https://github.com/posit-dev/ptd/commit/5fc673e455f414f5dab8f15d4b7a73320c04ee11))
* remove unnecessary FelixConfiguration adoption patch ([42cef46](https://github.com/posit-dev/ptd/commit/42cef46c82d23dbea6c17b2ba44dd9c3fa7b89cf))
* restore FelixConfiguration adoption patch with ignore_changes to prevent drift ([c56f7eb](https://github.com/posit-dev/ptd/commit/c56f7ebdc9a832286e1d48a6f94dc9927bfc52bb))


### Features

* add third_party_telemetry_enabled config to disable infra telemetry ([1135cbe](https://github.com/posit-dev/ptd/commit/1135cbe885e26fe011bf0abe77e7c317b5243dd8))
* pre-patch Installation CRD to allow Nftables dataplane on upgrade ([cdfcfb1](https://github.com/posit-dev/ptd/commit/cdfcfb1e4b17973f71016c6ab38ea6ad34157da7))
* upgrade Tigera Operator 3.29.3 → 3.31.4 ([cea1639](https://github.com/posit-dev/ptd/commit/cea16396e6ecbf6f1dd59487c5472819844696e8))

## [1.7.1](https://github.com/posit-dev/ptd/compare/v1.7.0...v1.7.1) (2026-04-06)


### Bug Fixes

* disable azure load balancer alerts until fixed ([2f2fe6f](https://github.com/posit-dev/ptd/commit/2f2fe6fd39d099ac390bab8ed3ef347af2a758c0))
* update tests to reflect disabled loadbalancer alerts ([16f7a8b](https://github.com/posit-dev/ptd/commit/16f7a8b44e8451e9d1a03d97ba417531c4c88686))

# [1.7.0](https://github.com/posit-dev/ptd/compare/v1.6.0...v1.7.0) (2026-04-02)


### Features

* add var to enable shell identification while using workon ([f9bf9ef](https://github.com/posit-dev/ptd/commit/f9bf9ef58933d9a63514228472c1f0d75052790d))

# [1.6.0](https://github.com/posit-dev/ptd/compare/v1.5.2...v1.6.0) (2026-04-02)


### Features

* new netapp throughput limit alert ([5678437](https://github.com/posit-dev/ptd/commit/56784378d0d1033e1a5929f327ea56502e9c6613))

## [1.5.2](https://github.com/posit-dev/ptd/compare/v1.5.1...v1.5.2) (2026-03-31)


### Bug Fixes

* bump default alb latency alert threshold ([fec5940](https://github.com/posit-dev/ptd/commit/fec59406a65b46ebed37b98db7089c1c3576aa68))

## [1.5.1](https://github.com/posit-dev/ptd/compare/v1.5.0...v1.5.1) (2026-03-26)


### Bug Fixes

* bump go directive to 1.25.6 (CVE-2025-61728, CVE-2025-61726) ([d416b1a](https://github.com/posit-dev/ptd/commit/d416b1a70ee736f04d3b8af4c6599f1dd79b55a8))
* upgrade google.golang.org/grpc to v1.79.3 (CVE-2026-33186) ([d882605](https://github.com/posit-dev/ptd/commit/d8826058e3a7ba7eee8b9924b6d1ebd912d9ffa9))

# [1.5.0](https://github.com/posit-dev/ptd/compare/v1.4.2...v1.5.0) (2026-03-20)


### Bug Fixes

* add tenant label back to metrics alert ([53dfbc2](https://github.com/posit-dev/ptd/commit/53dfbc23a5b2ce7e0ae3144bac3214ac173cff7c))
* alloy instance duplication bug ([ab2e645](https://github.com/posit-dev/ptd/commit/ab2e645a2c48b229c5027659faed5b89284ed0f8))
* azure load balancer metrics resource group and azure alert queries and formatting ([767acff](https://github.com/posit-dev/ptd/commit/767acffaef55e81750119a85403d3417929b84c0))
* bump default aws alb idle connection timeout ([3440fdf](https://github.com/posit-dev/ptd/commit/3440fdf61bfe2173dd0a4fdfe13e06d39101de75))
* change azure metric names and give better alert descriptions ([16fc658](https://github.com/posit-dev/ptd/commit/16fc6586b0c348aa3e5f0e59b6ab8c7d2b3afa08))
* correct workload.go ([089dce8](https://github.com/posit-dev/ptd/commit/089dce822ab9b475c9fd744aa43f8c2d58318774))
* correct worktree path in CLAUDE.md ([c28115e](https://github.com/posit-dev/ptd/commit/c28115e63a283b31be828e35aa5783c47cf06004))
* **docs:** correct dashboard deployment documentation inaccuracies ([ab73129](https://github.com/posit-dev/ptd/commit/ab7312978d31232e961816b9b0fc916421375f62))
* **docs:** correct dashboard UID description and add trailing newline ([2ebb899](https://github.com/posit-dev/ptd/commit/2ebb8992c80bdae5985799441d4aabf964ebef1e))
* ensure all alerts are always created ([28ccbf2](https://github.com/posit-dev/ptd/commit/28ccbf23a0e6351ee785568659cb8e9a1c3addb7))
* **grafana:** add missing cluster filters to unlinked panels in Posit Team Overview ([05fdccc](https://github.com/posit-dev/ptd/commit/05fdccc7d0da06d5b78a88defb1f5989ebc7e880))
* **grafana:** apply site filter consistently and correct version in Posit Team Overview ([d477d44](https://github.com/posit-dev/ptd/commit/d477d44bdbfb87a2aa7984234c93e8706e1de9d4))
* **grafana:** correct Connect panel titles to match query semantics ([9396999](https://github.com/posit-dev/ptd/commit/93969998026756c858d17024b4355b396638b08e))
* **grafana:** correct dashboard provisioning settings for posit_team_overview ([1284bdc](https://github.com/posit-dev/ptd/commit/1284bdc98f052b09ed9a51e4f6d5dd2b98cf5480))
* **grafana:** enable multi-cluster support for Kubernetes Global View dashboard ([388e320](https://github.com/posit-dev/ptd/commit/388e320e8090e6f9a4fd0eb730aeef3de54e648e))
* **grafana:** fix Package Manager panel query and display issues ([b0d8b1f](https://github.com/posit-dev/ptd/commit/b0d8b1f7a26e57d2c9e352a47ef4e94ea8841321))
* **grafana:** handle division by zero and fix labels in License Consumption gauge ([0337f5a](https://github.com/posit-dev/ptd/commit/0337f5aea0195aec734efa78285122fea3ab234e))
* **grafana:** prevent automatic time unit conversion in License days left panel ([fcc0ecb](https://github.com/posit-dev/ptd/commit/fcc0ecb0d336b728b82e8e97f47fbe5afc845978))
* **grafana:** remove inaccurate License expires panels from dashboard ([dbc436f](https://github.com/posit-dev/ptd/commit/dbc436f506ce8d0a08fd59e341c2607eb757cae4))
* **grafana:** remove orphaned cluster references from posit-team-overview transformations ([1c588e0](https://github.com/posit-dev/ptd/commit/1c588e02bb54c4c324ba35110f42895564318b39))
* **grafana:** standardize label ordering in by() clauses for license metrics ([63e1166](https://github.com/posit-dev/ptd/commit/63e1166676e1a32d6d5c95eb3a26c9d0f48da01a))
* **grafana:** use max aggregation for Connect global metrics ([0263879](https://github.com/posit-dev/ptd/commit/02638796f8c613e9ed446c998e7cf3989e50203a))
* **grafana:** use pattern match operator for site filter in Posit Team Overview ([de943c0](https://github.com/posit-dev/ptd/commit/de943c0dddcbf845631787d4ddd382021f86782e))
* improve alerting when no metrics received from one or all workloads ([9ffa0e8](https://github.com/posit-dev/ptd/commit/9ffa0e8398c9b4975dd3c28254f1dc8ee49401ef))
* lint ([ae55544](https://github.com/posit-dev/ptd/commit/ae555443b5b0c895deb7ff7543a310cb45320263))
* **python-pulumi:** implement robust RFC 1123 name sanitization with validation ([91e56c0](https://github.com/posit-dev/ptd/commit/91e56c03e8a612de3937e70731c73f67f5877e06))
* **python-pulumi:** resolve linter warnings in dashboard code ([cef03bb](https://github.com/posit-dev/ptd/commit/cef03bb400625c79d8f21934eec04435f439d10f))
* **python-pulumi:** sanitize dashboard names for Kubernetes RFC 1123 compliance ([1008253](https://github.com/posit-dev/ptd/commit/10082536a292d5dfedd040a734e9410d2bb124d3))
* quote descriptions in alerts with colon characters ([2423c6a](https://github.com/posit-dev/ptd/commit/2423c6aacee14025ec4867e0316ba83a263730b4))
* remove client_id and secrets_provider_client_id from azure_workload fixture ([f6a3fb9](https://github.com/posit-dev/ptd/commit/f6a3fb912fb387393a94c6f5dc60fa9400c3bb65))
* remove workload alert sidecar and fix azure resource graph query syntax ([6f83f76](https://github.com/posit-dev/ptd/commit/6f83f76f41fc0e84c8cc269d40aa1b436e493036))
* replace underscores in alerts generated via file ([ebf2319](https://github.com/posit-dev/ptd/commit/ebf23196a171b5f2eb81401b8aab0d2e42d5e5e6))
* resolve lint errors in test fixtures and conftest ([c69be20](https://github.com/posit-dev/ptd/commit/c69be2011bb8596fe03efdd5ff9c8d896ef9cac4))
* solve intermittent no data result with netapp latency alerts and adjust thresholds based on current workloads ([65fad8f](https://github.com/posit-dev/ptd/commit/65fad8f444a30cbdadee96c444dd0997a19f44bc))
* stop overriding team-operator image when not explicitly configured ([49f7b2c](https://github.com/posit-dev/ptd/commit/49f7b2c510fa5ab6cae59ef99f8c616fd2cc08c6))
* undo unrelated change ([569c8b3](https://github.com/posit-dev/ptd/commit/569c8b354f29fc5183cdb45ebb6dc5d569eacfff))
* undo unrelated change ([a7af92d](https://github.com/posit-dev/ptd/commit/a7af92d183319c8c8e7c68a1072956f27e12b5af))
* use custom_role for EKS access entry when configured ([d1a4aee](https://github.com/posit-dev/ptd/commit/d1a4aee6f62ca8ca66b330f9df771a7c6ced4d33))


### Features

* add Go↔Python config sync validation and standardize test fixtures ([bfa9f3d](https://github.com/posit-dev/ptd/commit/bfa9f3d343ec65d4ca7c1d4f1bcae4e862721308))
* add ppm-oidc-client-secret to site secret provisioning ([46ae5ac](https://github.com/posit-dev/ptd/commit/46ae5ace3457b775de80104f6cc79e2dc8afac7c))
* allow force for cluster upgrades ([fb990a3](https://github.com/posit-dev/ptd/commit/fb990a3ba4b9d0bc9f891f758e1ef4b3b41d332e))
* automatically recreate azure bastion vm with latest version ([0384239](https://github.com/posit-dev/ptd/commit/0384239007e4756f5792010083682cd162b89ee0))
* **azure:** add configurable bastion instance type ([36bb44d](https://github.com/posit-dev/ptd/commit/36bb44d557254479dd0d6eb3f0557a1ce379fafc))
* **grafana:** add cluster filter to all Posit Team Overview dashboard panels ([dcba6f2](https://github.com/posit-dev/ptd/commit/dcba6f22939f9621385009b061ebb85ec05de486))
* **grafana:** add Connect row to Posit Team Overview dashboard ([1440b2c](https://github.com/posit-dev/ptd/commit/1440b2ccfcc472c935e997156c770ea9d9e83a5b))
* **grafana:** add Package Manager row to Posit Team Overview dashboard ([03ea325](https://github.com/posit-dev/ptd/commit/03ea325430ba78e3d4acf59b61864cf60f5df5a8))
* **grafana:** improve Running Version panel display in Posit Team Overview dashboard ([cdd1b7a](https://github.com/posit-dev/ptd/commit/cdd1b7a62f8252d45933165b09b6378b7b417ca0))
* support per-workload custom tags on AKS resources ([e52c0c0](https://github.com/posit-dev/ptd/commit/e52c0c0ee07f79f44683788e127f99e51311eb9f))
* support setting externally created route table on private azure subnet ([a0f3711](https://github.com/posit-dev/ptd/commit/a0f3711f7cbb21077c811fe025f5ce3d2a7c7641))


### Reverts

* undo unintended Justfile change ([4858593](https://github.com/posit-dev/ptd/commit/4858593e4f435e728a06e55bc34bcdb98bb4183e))

## [1.4.2](https://github.com/posit-dev/ptd/compare/v1.4.1...v1.4.2) (2026-02-13)


### Bug Fixes

* do not use key auth for storage accounts due to security warnings ([3e4e860](https://github.com/posit-dev/ptd/commit/3e4e860889f9d52fcfe78d67f7d5de1eb56546c8))
* enable azure auth in the cli when run in AWS Workspace ([5b846e4](https://github.com/posit-dev/ptd/commit/5b846e4866827ed790874a30dbb05423407f3ee1))

## [1.4.1](https://github.com/posit-dev/ptd/compare/v1.4.0...v1.4.1) (2026-02-10)


### Bug Fixes

* **eks:** add explicit resource dependencies for cluster provisioning ([072f84e](https://github.com/posit-dev/ptd/commit/072f84ebdd870cf5cee7b3a3bc6b64602295eb28))
* **eks:** restore parallel execution for Tigera and node groups ([d6a8587](https://github.com/posit-dev/ptd/commit/d6a858703b16ed37a036dba891f1585a8cf0da69))
* **persistent:** remove AWS-only guard from mimir password sync ([9e70212](https://github.com/posit-dev/ptd/commit/9e702129903fb69ddc4ebdf98fb8de4d3b6481ac))
* **persistent:** skip mimir password check for control rooms ([7bec570](https://github.com/posit-dev/ptd/commit/7bec570f3e5145fc6484156ffa39b7c268b45804))
* **team-operator:** create posit-team-system namespace before migration resources ([b074d4f](https://github.com/posit-dev/ptd/commit/b074d4f1cd67c4ffbff7075bac4fbb71338e1100))
* **team-operator:** skip await on Helm release to debug failures ([35b38a3](https://github.com/posit-dev/ptd/commit/35b38a3867441d2704b3a259fcecd207bb408cec))
* **tigera:** update Calico Helm chart repository URL ([511bbb3](https://github.com/posit-dev/ptd/commit/511bbb3bc5217994316b4934be0619a46ab25394))


### Reverts

* remove skip_await from team-operator Helm release ([f2c8293](https://github.com/posit-dev/ptd/commit/f2c8293b1214607d71e830b9219936808c72bdd9))
* **team-operator:** remove explicit posit-team-system namespace ([7b64328](https://github.com/posit-dev/ptd/commit/7b6432843a103a734744f5f6f13310dfb4ed8247))

# [1.4.0](https://github.com/posit-dev/ptd/compare/v1.3.0...v1.4.0) (2026-02-09)


### Bug Fixes

* remove env copy ([931661d](https://github.com/posit-dev/ptd/commit/931661d22c34e31504c6e13d74c891d0ae6b1267))


### Features

* add azure workload support to k9s command ([44d135c](https://github.com/posit-dev/ptd/commit/44d135cea78879a29b525668abc5b4611b17786b))

# [1.3.0](https://github.com/posit-dev/ptd/compare/v1.2.1...v1.3.0) (2026-02-06)


### Bug Fixes

* **lib:** fix flaky TestGenerateRandomString test ([74755d3](https://github.com/posit-dev/ptd/commit/74755d33a3f0b6fe7062935b6b57a9d81244c5b5))


### Features

* **control-room:** add EKS access entries support ([b739db1](https://github.com/posit-dev/ptd/commit/b739db163c8fe5de2f5c9d61eeaf1b7727909d85)), closes [#79](https://github.com/posit-dev/ptd/issues/79)
* **eks:** enable access entries by default ([3a538f6](https://github.com/posit-dev/ptd/commit/3a538f6c10d7a8edb901504122b3fe5379d3471a)), closes [#111](https://github.com/posit-dev/ptd/issues/111)

## [1.2.1](https://github.com/posit-dev/ptd/compare/v1.2.0...v1.2.1) (2026-02-03)


### Bug Fixes

* support workon for custom steps ([2ef2752](https://github.com/posit-dev/ptd/commit/2ef2752392f851a19521e5b714a6db72da6e0226))

# [1.2.0](https://github.com/posit-dev/ptd/compare/v1.1.3...v1.2.0) (2026-02-03)


### Features

* add workflow to handle team-operator version updates ([2541d23](https://github.com/posit-dev/ptd/commit/2541d2336c9cf1838c01eb8323e35280cb17eb28))

## [1.1.3](https://github.com/posit-dev/ptd/compare/v1.1.2...v1.1.3) (2026-01-28)


### Bug Fixes

* **team-operator:** add retain_on_delete protection for CRDs and namespace ([8c2d8ce](https://github.com/posit-dev/ptd/commit/8c2d8ced41953afa6f1a0bd4e5c5db18f3b29880))
* **team-operator:** simplify to namespace protection only ([39c179a](https://github.com/posit-dev/ptd/commit/39c179a022b3b2078f25a8b316054fbc83a7c45b))

## [1.1.2](https://github.com/posit-dev/ptd/compare/v1.1.1...v1.1.2) (2026-01-28)


### Bug Fixes

* **fsx:** ignore daily_automatic_backup_start_time in diffs ([ecf7cb0](https://github.com/posit-dev/ptd/commit/ecf7cb0f2018d69d298a6be775dc306abb94d0db)), closes [#5](https://github.com/posit-dev/ptd/issues/5)

## [1.1.1](https://github.com/posit-dev/ptd/compare/v1.1.0...v1.1.1) (2026-01-27)


### Bug Fixes

* clean up repo references to use posit-dev ([470b829](https://github.com/posit-dev/ptd/commit/470b829129af20257a60cff878e4e9dcc9f6b11d))

# [1.1.0](https://github.com/posit-dev/ptd/compare/v1.0.2...v1.1.0) (2026-01-21)


### Features

* **monitoring:** add container metrics collection for pod debugging ([23b597f](https://github.com/posit-dev/ptd/commit/23b597f72a6a01c356cb2a7d64453901041a3f09))

## [1.0.2](https://github.com/posit-dev/ptd/compare/v1.0.1...v1.0.2) (2026-01-21)


### Bug Fixes

* add helm.sh/resource-policy: keep to CRD patch ([e175604](https://github.com/posit-dev/ptd/commit/e175604caacb464371f22cf37393b35d8ee9ed9c))

## [1.0.1](https://github.com/posit-dev/ptd/compare/v1.0.0...v1.0.1) (2026-01-16)


### Bug Fixes

* add missing site yaml for sites step ([e28e8e5](https://github.com/posit-dev/ptd/commit/e28e8e5a80ea788b5d33c26eae7f7e1c78e4368e))

# 1.0.0 (2026-01-15)


### Features

* add documentation (docs/) ([986bec5](https://github.com/posit-dev/ptd/commit/986bec56f2d4eb0e55b03125f124063fdd09c723))
* add end-to-end tests (e2e/) ([bc3a4b0](https://github.com/posit-dev/ptd/commit/bc3a4b0ba1924c0caf87d6e5b2bb9df699f549e2))
* add example configurations (examples/) ([18a4683](https://github.com/posit-dev/ptd/commit/18a4683be572e2119886d1131e72ec45e53e5f41))
* add GitHub Actions workflows (.github/workflows/) ([bd44f3b](https://github.com/posit-dev/ptd/commit/bd44f3bd3543e5d8a5895494b4dcfacb50d5e7d2))
* add Go CLI (cmd/) ([07fd413](https://github.com/posit-dev/ptd/commit/07fd4132afb21d5c97370a1a855186aec1ce19d6))
* add project configuration files ([be217cd](https://github.com/posit-dev/ptd/commit/be217cd714cc7a94de595a54c68c90ca4e85ec94))
* add Python Pulumi IaC package (python-pulumi/) ([84cbe96](https://github.com/posit-dev/ptd/commit/84cbe96283d41292783cc44d6bbe66adb0b2902c))
* add root build and config files ([50adb12](https://github.com/posit-dev/ptd/commit/50adb12af85c6cdf4938cff341953727c51a87be))
* add shared Go libraries (lib/) ([3d52c6f](https://github.com/posit-dev/ptd/commit/3d52c6f4763ab2694373c8dec7f72d3d04fdd7aa))
* **ci:** add semantic versioned releases ([12cbfba](https://github.com/posit-dev/ptd/commit/12cbfbaf7553e6453cc233b5f4df8acfe68332cb))
