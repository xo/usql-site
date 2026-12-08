---
title: Code signing policy
description: How the programs of a usql release are signed, who can sign them, and what usql sends over the network.
sidebar:
  order: 3
---

Free code signing provided by [SignPath.io](https://about.signpath.io), certificate by [SignPath Foundation](https://signpath.org).

The Windows program of each release, `usql.exe`, has an Authenticode signature from SignPath Foundation. The macOS programs have a Developer ID signature, and Apple notarizes them. The Linux programs are not signed, but the apt and dnf repositories are signed with a key. [Install usql](/start/install/) has the fingerprint of the key.

## How a release is signed

The Release workflow of [xo/usql](https://github.com/xo/usql) builds every program on a runner that GitHub hosts, from the tag of the release. The workflow sends the Windows program to SignPath, and SignPath signs it only when these conditions are true:

1. The program comes from that workflow, on a runner that GitHub hosts.
2. An approver approves the signing request in SignPath.

SignPath signs only programs that the project builds from its own source. It does not sign a program from another project.

## Team roles

- Committers and reviewers: the [members of the xo organization](https://github.com/orgs/xo/people) on GitHub.
- Approvers: the owners of the xo organization on GitHub.

Each person in a role uses multi-factor authentication on GitHub and on SignPath.

## Privacy

This program will not transfer any information to other networked systems unless specifically requested by the user or the person installing or operating it.

usql connects to the databases that you open. It does not check for updates and it does not send usage data. A database driver can connect to another host when a statement asks for it. For example, DuckDB downloads an extension when a statement installs or loads one.
