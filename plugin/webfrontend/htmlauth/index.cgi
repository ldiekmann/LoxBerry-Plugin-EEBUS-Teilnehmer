#!/usr/bin/perl

use strict;
use warnings;
use LoxBerry::Web ();

if (!$ENV{REMOTE_USER}) {
    print "Status: 401 Unauthorized\r\n";
    print "WWW-Authenticate: Basic realm=\"Loxberry Administration\"\r\n";
    print "Content-Type: text/plain; charset=utf-8\r\n";
    print "Cache-Control: no-store\r\n\r\n";
    print "LoxBerry-Administrator-Anmeldung erforderlich.\n";
    exit;
}

print "Cache-Control: no-store\n";
our $htmlhead = '<link rel="stylesheet" href="shell.css"><script src="shell.js" defer></script>';

my $title = 'EEBUS-Teilnehmer';
my $binary = 'REPLACELBPBINDIR/eebus-bridge';

if (-x $binary) {
    if (open(my $fh, '-|', $binary, 'version')) {
        my $version = <$fh>;
        my $success = close($fh);

        if ($success && defined($version)) {
            chomp($version);
            if ($version =~ /\A[0-9]+\.[0-9]+\.[0-9]+(?:-[a-zA-Z0-9.-]+)?\z/) {
                $title .= " v$version";
            }
        }
    }
}

LoxBerry::Web::lbheader($title, '', '', 'nojqm');
print <<'HTML';
<iframe id="eebus-panel" class="eebus-panel" src="panel.cgi" title="EEBUS-Teilnehmer Einstellungen">
  <a href="panel.cgi">EEBUS-Teilnehmer direkt öffnen</a>
</iframe>
HTML
LoxBerry::Web::lbfooter();
