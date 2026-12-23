# A stand-in plugin for tests: a service and a file, nothing fetched.
{ pkgs, ... }:
{
  environment.etc."dummy-plugin".text = "dummy plugin is on\n";
  systemd.services.dummy-plugin = {
    wantedBy = [ "multi-user.target" ];
    serviceConfig.ExecStart = "${pkgs.coreutils}/bin/sleep infinity";
  };
}
