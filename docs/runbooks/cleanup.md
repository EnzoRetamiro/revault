# Recover after incomplete cleanup

Use this procedure after exit 6, a hard kill or a Docker interruption. Stop
new drills until you understand which resources belong to the failed run.

1. Retrieve the exact 32-character drill ID from the report. For a demo
   source, use the source ID from verbose logs or the cleanup failure message.
2. Confirm you are using the same local Docker context as the original run.
   Restore access to that daemon first.
3. List matching containers and inspect the full ID. Replace placeholders
   with verified literal values.

   ```sh
   docker ps -a --no-trunc --filter label=io.revault.drill=DRILL_ID
   docker inspect --format '{{.Name}} {{.Config.Labels}} {{.State.Status}} {{.Created}}' FULL_CONTAINER_ID
   ```

4. Verify the name is `revault-DRILL_ID`, the label value matches exactly,
   the creation time agrees and no active drill owns the instance. If the
   evidence is ambiguous, leave it in place and investigate. An empty list
   after a daemon timeout warrants a second check once the daemon is stable.
5. For a confirmed abandoned container only, run
   `docker rm --force --volumes FULL_CONTAINER_ID` and repeat the filtered
   listing. No broad prune, image removal or shared network removal is needed.
6. Review any private temporary demo directory left on the host after a hard
   kill. Preserve the registered source archive. Record what you found and
   rerun the healthy demo before resuming drills.
