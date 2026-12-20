# Turns a list of plugin names into NixOS modules, from a catalog (data/plugins.nix).
#
# Each plugin's source is fetched with builtins.fetchTree pinned to its commit and content hash,
# which pure evaluation accepts, and its `entry` file is imported as a module. The entry file is
# a plain NixOS module that builds its own packages with the system's `pkgs`, so plugins share
# the image's nixpkgs (and a binary cache keyed on it).
#
# A catalog entry may carry `path` instead of url/rev/narHash; only tests use that.
{ lib, catalog }:
let
  namePattern = "[a-z0-9][a-z0-9-]{0,31}";
  source =
    name: p:
    if p ? path then
      p.path
    else
      builtins.fetchTree {
        type = "git";
        inherit (p) url rev narHash;
        shallow = true;
      };
  module =
    name:
    let
      p = catalog.${name} or (throw "datum-node-image: plugin '${name}' is not in this release's plugin list");
    in
    assert lib.assertMsg (builtins.match namePattern name != null) "datum-node-image: bad plugin name '${name}'";
    "${source name p}/${p.entry}";
in
{
  inherit namePattern;
  modules = enabled: map module (lib.unique enabled);
  # what the setup page shows: everything but the fetch details
  view = lib.mapAttrs (
    name: p:
    {
      inherit name;
      title = p.title or name;
      description = p.description or "";
      page = p.page or null;
      memoryMB = p.memoryMB or null;
      homepage = p.homepage or null;
      rev = p.rev or "local";
    }
  ) catalog;
}
