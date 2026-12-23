# The plugins the setup page offers. Each entry is a NixOS module in someone else's repository,
# pinned to an exact commit and content hash, so this list (and the release tag that signs it)
# decides exactly what code a box can switch on. See docs/plugins.md.
#
#   <name> = {
#     title = "Shown on the Plugins page";
#     description = "One or two sentences for the owner.";
#     url = "https://example.org/someone/plugin.git";   # git, fetched over https
#     rev = "<40 hex>";                                  # the commit
#     narHash = "sha256-...";                            # nix flake prefetch git+<url>?rev=<rev>
#     entry = "datum-node-image/plugin.nix";             # the module inside the repository
#     page = 8442;                                       # optional: HTTPS port of the plugin's own page
#     memoryMB = 300;                                    # optional: rough extra memory, shown to the owner
#     homepage = "https://...";                          # optional
#   };
#
# <name>: lowercase letters, digits and "-", at most 32 characters.
{
  basicswap = {
    title = "BasicSwap";
    description = "Atomic swaps between XBT, BTC and XMR from your own node, with offers over Nostr. No exchange holds your coins.";
    url = "https://git.lazarus-xbt.xyz/AwokenLazarus/basicswap-connorslab.git";
    rev = "d8b1766874391b458f57607b9aa12167e2886663";
    narHash = "sha256-kJcm1KhFaN48Irck6vuJW0+UkNnl9/hw6WiVI6lkpbw=";
    entry = "nix/datum-node-image-plugin.nix";
    page = 8445;
    memoryMB = 500;
  };

  lightning-stream = {
    title = "Lightning Stream";
    description = "A Lightning node and pay-as-you-go services: buy or sell web apps, files, AI and more, paid piece by piece over Lightning.";
    url = "https://git.lazarus-xbt.xyz/AwokenLazarus/Lightning-Stream.git";
    rev = "c391fdea6bfacac028f0bb94d01cf0487c5dc34b";
    narHash = "sha256-oNYhUeWHL4VprAOcEpLVmJUYT0YZRDLcT9Gh3FOlw2M=";
    entry = "nix/datum-node-image-plugin.nix";
    page = 8443;
    memoryMB = 400;
  };

  shoal = {
    title = "Shoal";
    description = "A mining pool with no operator: miners share rewards through a shared chain of shares. Testnet4 alpha, with its own pruned testnet4 node.";
    url = "https://git.lazarus-xbt.xyz/AwokenLazarus/Shoal.git";
    rev = "08212cd450479a6d4d6a4ee6327834e6ad79c8ac";
    narHash = "sha256-etjZ0yPsIWGuJfdScsV7spWjTFyAjsMMLxNFiVllLN4=";
    entry = "variants/datum-node-image/plugin.nix";
    page = 8442;
    memoryMB = 600;
  };
}
