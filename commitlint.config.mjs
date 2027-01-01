export default {
  extends: ["@commitlint/config-conventional"],
  // The release workflow, here and upstream, writes "chore: Release vX.Y.Z".
  ignores: [(message) => /^chore: Release v\d+\.\d+\.\d+/.test(message)],
};
