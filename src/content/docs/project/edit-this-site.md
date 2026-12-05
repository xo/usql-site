---
title: Edit this site
description: Change a page of usql.app in the web editor, or suggest a change in a discussion.
sidebar:
  order: 1
---

The pages of usql.app are Markdown files in the repository [xo/usql-site](https://github.com/xo/usql-site), in `src/content/docs`.

## In the web editor

The editor is at [usql.app/admin/](/admin/). It is Sveltia CMS, and it saves each change as a commit to the repository. You need write access to the repository.

## Suggest a change

The repository takes no pull requests and no issues. To suggest a change to a page, or to report a fault in one, start a discussion in [the discussions of xo/usql-site](https://github.com/xo/usql-site/discussions). Name the page, and say what is wrong or missing.

## Recordings

A recording is a file in `public/casts`, which the program `cmd/record` of the repository writes from a script in `recordings`. A page shows it with a line such as:

```md
::cast[A first session with usql]{name="tour"}
```

Do not edit a recording by hand. Change its script and record it again.
