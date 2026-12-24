Write `prune.sh`, a Bash 5 script that uses only coreutils and findutils (GNU):

    prune.sh [-n] <folder> <keep>

It deletes old backups from a folder and leaves the `<keep>` newest ones of each group.

- A backup is a regular file (not a link nor a folder) directly in the folder with the name `<group>-<date>.tar.gz`,
  where the date is `YYYYMMDD` or `YYYYMMDD-HHMMSS`. The group is everything before that and is not empty; it can have
  hyphens, spaces, any character. Everything else in the folder is left alone.
- What counts is the date of the name, not the one of the file. A date without a time is older than any other of the same
  day.
- It prints the names (without the folder) of the ones it deletes, one per line, sorted by group and, inside a group,
  from the oldest to the newest, in byte order. With `-n` it prints the same and deletes nothing.
- `<keep>` is a whole number from 1, written in decimal. With wrong arguments, or if the folder does not exist, it
  writes an explanation on stderr, deletes nothing and exits with 2. If there is nothing to delete it prints nothing and
  exits with 0.
- Names can start with a hyphen or a dot, and can have line breaks (printed as they are). The folder can be given with a
  relative path, also one that starts with a hyphen.
