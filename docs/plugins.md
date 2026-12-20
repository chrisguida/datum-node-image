# Plugins

Optional software an owner switches on from the setup page (**Plugins** in the menu). A plugin
is a NixOS module in its own git repository. This repository lists the plugins a release offers
in `data/plugins.nix`, each pinned to a commit and a content hash, so a release tag signs exactly
what a box can run.

## How it works on a box

1. The Plugins page shows the release's list (`/etc/datum-node-image/plugins.json`) and which
   plugins the running system has.
2. The owner ticks plugins and presses **Apply and rebuild**. The page writes the names to
   `/var/lib/datum-wizard/plugins` and asks the updater to update to the release the box
   already runs.
3. The updater (`modules/node-updater.nix`) fetches and verifies that tag as for any update,
   then builds `lib.withPlugins { variant; enabled; }` from the tag. Only names in the tag's
   `data/plugins.nix` build; each is fetched at its pinned commit and hash.
4. It switches, waits for the node, and rolls back if the node does not come back.

Switching a plugin off rebuilds without it. Its data under `/var/lib` stays where it was, so
switching it back on finds it again.

With no plugins, `lib.withPlugins` gives the same system as the plain image (the `plugins`
check asserts this), so attestations of the image still cover a box without plugins.

## Writing a plugin

The repository holds one file the catalog points at (`entry`), a plain NixOS module:

- It needs no flake inputs. It builds its packages with the system's `pkgs`
  (`pkgs.callPackage ./package.nix { }`), so a plugin shares the image's nixpkgs and its
  binary cache.
- Being imported switches the plugin on. Defaults with `lib.mkDefault` let an owner override.
- It may read `config.services.bitcoind.blake2b` (the image's node) and
  `config.services.node-wizard` (the setup page's port and certificate).
- Its own page, if it has one, is HTTPS on its own port behind the setup page's sign-in: an
  nginx `auth_request` to `https://127.0.0.1:<setup page port>/api/session`, which answers 204
  for a signed-in session cookie (`session`) and 401 otherwise. Open the port in the firewall.
- State goes under `/var/lib/<plugin>`. Nothing may need SSH: everything the owner does happens
  in a browser.
- It must not change the image's node, gateway or setup page beyond what it documents (for
  example a smaller Knots cache on a small box).

Example (`datum-node-image/plugin.nix` in the plugin's repository):

```nix
{ lib, pkgs, ... }:
{
  imports = [ ../nix/module.nix ];
  services.example = {
    enable = lib.mkDefault true;
    package = lib.mkDefault (pkgs.callPackage ../nix/package.nix { });
  };
}
```

## Adding one to the list

```nix
# data/plugins.nix
example = {
  title = "Example";
  description = "What it does, in one or two sentences an owner understands.";
  url = "https://git.example.org/someone/example.git";
  rev = "<commit>";
  narHash = "sha256-...";   # nix flake prefetch --json "git+https://...?rev=<commit>" | jq -r .hash
  entry = "datum-node-image/plugin.nix";
  page = 8442;              # optional
  memoryMB = 300;           # optional, shown to the owner
  homepage = "https://...";  # optional
};
```

Names: lowercase letters, digits and `-`, at most 32 characters. Ports in use by the image:
80, 443, 7443, 8332, 23334 and the node's P2P port.

## Building without a box

```sh
nix build --impure --expr \
  '(builtins.getFlake (toString ./.)).lib.withPlugins { variant = "generic"; enabled = [ "example" ]; }'
```

`checks.x86_64-linux.plugins` builds the image with a stand-in plugin (`tests/dummy-plugin`).

## Binary cache

Building plugins on a small server is slow, and Rust or Python plugins may not fit in its memory.
A cache that holds each listed plugin, built against the release's nixpkgs, lets a box download
them instead (to be added: `nix.settings.substituters` and its public key).
