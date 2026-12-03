{
  description = "harnessator - package manager and policy layer for AI coding-harness configuration";

  inputs.nixpkgs.url = "github:NixOS/nixpkgs/nixpkgs-unstable";

  outputs = { self, nixpkgs }:
    let
      # version and sha256 lines are auto-bumped by the release pipeline
      # (scripts/bump-packages.sh) from the release's checksums file.
      version = "1.1.2"; # bump:version
      tag = "v${version}";

      # hex sha256 straight from harnessator_${tag}_checksums.txt
      # (nix fetchurl accepts hex; one truth with install.sh and brew)
      sha256For = {
        "x86_64-linux"       = "1a9c0a711c04431df23c846448a6e29a52871e493d140a1c3f73bcf5914ca84d"; # bump:sha:linux_amd64
        "aarch64-linux"       = "28cafad3888e0dde93ee1c2f21e7b4890c67f844bd69c2b9e7bd6f02fc895693"; # bump:sha:linux_arm64
        "x86_64-darwin"       = "8924acf2f20fca74a4498a89f02f2d52dc2f56d2b255783a67bdbf179ca5281d"; # bump:sha:darwin_amd64
        "aarch64-darwin"       = "b5320cfc670bf60e6c66a8b1fb98853afd1e2a12aee125f3b9c8cd9ecbaff712"; # bump:sha:darwin_arm64
      };

      assetFor = {
        "x86_64-linux" = "linux_amd64";
        "aarch64-linux" = "linux_arm64";
        "x86_64-darwin" = "darwin_amd64";
        "aarch64-darwin" = "darwin_arm64";
      };

      mkPackage = system:
        let pkgs = import nixpkgs { inherit system; };
        in pkgs.stdenvNoCC.mkDerivation {
          pname = "harnessator";
          inherit version;

          src = pkgs.fetchurl {
            url = "https://github.com/aignerdevelopment/harnessator/releases/download/${tag}/harnessator_${tag}_${assetFor.${system}}.tar.gz";
            sha256 = sha256For.${system};
          };

          dontConfigure = true;
          dontBuild = true;

          installPhase = ''
            runHook preInstall
            mkdir -p "$out/bin"
            bin="$(find . -maxdepth 1 -type f -name 'harnessator_*' | head -n1)"
            install -m755 "$bin" "$out/bin/harnessator"
            if [ -f LICENSE ]; then install -Dm644 LICENSE "$out/share/licenses/harnessator/LICENSE"; fi
            runHook postInstall
          '';
        };
    in {
      packages = builtins.listToAttrs (map
        (system: {
          name = system;
          value = {
            default = mkPackage system;
            harnessator = mkPackage system;
          };
        })
        (builtins.attrNames sha256For));
    };
}
