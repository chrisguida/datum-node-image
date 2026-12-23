{
  description = "Reproducible VPS image: pruned Bitcoin Knots + DATUM gateway (bitcoin, BLAKE2b proof of work)";

  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";
    disko = {
      url = "github:nix-community/disko";
      inputs.nixpkgs.follows = "nixpkgs";
    };
  };

  outputs =
    {
      self,
      nixpkgs,
      disko,
    }:
    let
      systems = [
        "x86_64-linux"
        "aarch64-linux"
      ];
      forAllSystems = f: nixpkgs.lib.genAttrs systems f;

      overlay = final: prev: {
        bitcoind-knots-bin = final.callPackage ./pkgs/bitcoind-knots-bin.nix { };
        datum-gateway-convoy = final.callPackage ./pkgs/datum-gateway.nix { variant = "convoy"; };
        datum-gateway-iohzrd = final.callPackage ./pkgs/datum-gateway.nix { variant = "iohzrd"; };
        ratum-gateway = final.callPackage ./pkgs/ratum-gateway.nix { };
        node-wizard = final.callPackage ./pkgs/node-wizard { };
        # a function: { height, blockhash, utxoHash, chainTxCount } -> Knots with that snapshot in chainparams
        bitcoind-knots-patched = final.callPackage ./pkgs/bitcoind-knots-patched.nix { };
      };

      mkHost =
        extraModules:
        nixpkgs.lib.nixosSystem {
          modules = [
            { nixpkgs.hostPlatform = "x86_64-linux"; }
            { nixpkgs.overlays = [ overlay ]; }
            # the revision this system was built from, for /etc/datum-node-image/image.json
            { datum-node-image.rev = self.rev or self.dirtyRev or "unknown"; }
            self.nixosModules.datum-gateway
            self.nixosModules.blake2b-node
            self.nixosModules.node-wizard
            self.nixosModules.fast-start
            self.nixosModules.image-info
            self.nixosModules.node-updater
            self.nixosModules.plugins
            ./hosts/common.nix
          ]
          ++ extraModules;
        };

      images = self.nixosConfigurations.blake2b-vps-image.config.system.build.images;

      # nixpkgs gzips the DigitalOcean image with the file's mtime in the gzip
      # header, which makes the published file differ between otherwise identical
      # builds. Re-compress without name and timestamp so it reproduces.
      deterministicGzip =
        pkgs: drv:
        pkgs.runCommand "${drv.name}-deterministic" { nativeBuildInputs = [ pkgs.gzip ]; } ''
          mkdir -p $out
          for f in ${drv}/*.qcow2.gz; do
            gunzip -c "$f" | gzip -9 -n > "$out/$(basename "$f")"
          done
          for f in ${drv}/*.img; do
            gzip -9 -n -c "$f" > "$out/$(basename "$f").gz"
          done
          cp -r ${drv}/nix-support $out/ 2>/dev/null || true
        '';
    in
    {
      overlays.default = overlay;

      nixosModules = {
        datum-gateway = ./modules/datum-gateway.nix;
        blake2b-node = ./modules/blake2b-node.nix;
        node-wizard = ./modules/node-wizard.nix;
        fast-start = ./modules/fast-start.nix;
        image-info = ./modules/image-info.nix;
        node-updater = ./modules/node-updater.nix;
        plugins = ./modules/plugins.nix;
      };

      # A system of this image with plugins (names from data/plugins.nix) added, as the updater
      # builds it: `variant` is the image.json variant the box runs. With no plugins this is the
      # same derivation as the plain image's system.
      lib.withPlugins =
        {
          variant,
          enabled ? [ ],
          catalog ? import ./data/plugins.nix,
        }:
        let
          plugins = import ./lib/plugins.nix {
            inherit (nixpkgs) lib;
            inherit catalog;
          };
          base =
            if variant == "anywhere" then
              self.nixosConfigurations.blake2b-vps-anywhere
            else
              self.nixosConfigurations.blake2b-vps-image;
          host =
            if enabled == [ ] then
              base
            else
              base.extendModules {
                modules = plugins.modules enabled ++ [
                  {
                    datum-node-image.plugins = {
                      inherit catalog;
                      enabled = nixpkgs.lib.unique enabled;
                    };
                  }
                ];
              };
        in
        if variant == "anywhere" then
          host.config.system.build.toplevel
        else
          host.config.system.build.images.${variant}.passthru.config.system.build.toplevel;

      nixosConfigurations = {
        # disk images (system.build.images.<variant>)
        blake2b-vps-image = mkHost [ ./hosts/image.nix ];
        # nixos-anywhere / rescue-mode install
        blake2b-vps-anywhere = mkHost [
          disko.nixosModules.disko
          ./hosts/anywhere.nix
        ];
      };

      packages = forAllSystems (
        system:
        let
          pkgs = import nixpkgs {
            inherit system;
            overlays = [ overlay ];
          };
        in
        {
          inherit (pkgs)
            bitcoind-knots-bin
            datum-gateway-convoy
            datum-gateway-iohzrd
            ratum-gateway
            node-wizard
            ;
        }
        // nixpkgs.lib.optionalAttrs (system == "x86_64-linux") {
          # the generic image boots from BIOS and UEFI on any provider; the raw .img and its
          # gzip for URL imports (Vultr) and DigitalOcean, the qcow2 for LunaNode
          image-generic = images.generic;
          image-generic-gz = deterministicGzip pkgs images.generic;
          image-generic-qcow2 = images.generic-qcow2;
          # provider-specific variants from before the generic image
          image-qcow2 = images.qemu-efi;
          image-raw-efi = images.raw-efi;
          image-raw-bios = images.raw;
          image-digitalocean = deterministicGzip pkgs images.digital-ocean;
        }
      );

      checks = forAllSystems (
        system:
        {
          inherit (self.packages.${system})
            bitcoind-knots-bin
            datum-gateway-convoy
            datum-gateway-iohzrd
            ratum-gateway
            node-wizard
            ;
        }
        // nixpkgs.lib.optionalAttrs (system == "x86_64-linux") {
          # lib.withPlugins: no plugins gives the plain image's system; a plugin's module ends up in
          # the system and in /etc/datum-node-image (offered list, enabled names)
          plugins =
            let
              pkgs = nixpkgs.legacyPackages.${system};
              catalog = {
                dummy = {
                  title = "Dummy";
                  path = ./tests/dummy-plugin;
                  entry = "plugin.nix";
                  page = 8499;
                };
              };
              plain = self.lib.withPlugins { variant = "generic"; };
              withDummy = self.lib.withPlugins {
                variant = "generic";
                enabled = [ "dummy" ];
                inherit catalog;
              };
              image = images.generic.passthru.config.system.build.toplevel;
            in
            assert plain == image;
            pkgs.runCommand "plugins-check" { nativeBuildInputs = [ pkgs.jq ]; } ''
              set -eu
              test -e ${withDummy}/etc/dummy-plugin
              grep -q dummy-plugin.service ${withDummy}/etc/systemd/system/multi-user.target.wants/dummy-plugin.service 2>/dev/null \
                || test -e ${withDummy}/etc/systemd/system/dummy-plugin.service
              jq -e '.enabled == ["dummy"] and .offered.dummy.page == 8499' ${withDummy}/etc/datum-node-image/plugins.json
              jq -e '.enabled == []' ${image}/etc/datum-node-image/plugins.json
              ! test -e ${image}/etc/dummy-plugin
              touch $out
            '';
        }
      );
    };
}
