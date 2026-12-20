# datum-node-image.plugins
#
# Optional software that the owner switches on from the setup page's Plugins page. The list
# of plugins a release offers is data/plugins.nix (each pinned to a commit and content hash);
# the plugins switched on are the names in `enabled`. flake.nix (lib.withPlugins) builds a
# system with those plugins' modules added; the updater calls it with the names the owner
# chose. This module only records what was built, for the setup page:
# /etc/datum-node-image/plugins.json (the offered list) and image.json's `plugins`.
{
  config,
  lib,
  ...
}:
let
  cfg = config.datum-node-image.plugins;
  plugins = import ../lib/plugins.nix {
    inherit lib;
    inherit (cfg) catalog;
  };
in
{
  options.datum-node-image.plugins = {
    catalog = lib.mkOption {
      type = lib.types.attrsOf lib.types.attrs;
      default = import ../data/plugins.nix;
      defaultText = lib.literalExpression "import ./data/plugins.nix";
      description = "The plugins this release offers (see data/plugins.nix).";
    };

    enabled = lib.mkOption {
      type = lib.types.listOf (lib.types.strMatching plugins.namePattern);
      default = [ ];
      description = "Plugins built into this system. Set by lib.withPlugins, not by hand.";
    };
  };

  config = {
    assertions = map (n: {
      assertion = cfg.catalog ? ${n};
      message = "datum-node-image.plugins.enabled: '${n}' is not in the plugin list";
    }) cfg.enabled;

    environment.etc."datum-node-image/plugins.json".text = builtins.toJSON {
      offered = plugins.view;
      inherit (cfg) enabled;
    };
  };
}
