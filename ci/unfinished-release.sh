#!/bin/sh
# Prints the version tag of the checked out commit when that version is not
# published: a release run made the tag and then failed. Prints nothing when
# there is no such tag, or its release is out.
set -eu

tag=$(git tag --points-at HEAD --list 'v*' --sort=-version:refname | head -n 1)
[ -n "$tag" ] || exit 0

if draft=$(gh release view "$tag" --repo "$GITHUB_REPOSITORY" --json isDraft --jq .isDraft 2>&1); then
	[ "$draft" = true ] || exit 0
else
	# Anything but a missing release, such as GitHub being down, is an error.
	case $draft in
	*"release not found"*) ;;
	*) echo "$draft" >&2 && exit 1 ;;
	esac
fi
echo "$tag"
