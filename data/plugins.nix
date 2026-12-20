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
}
