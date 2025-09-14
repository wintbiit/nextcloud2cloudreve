# Script to migrate from [nextcloud](https://nextcloud.com/) to [cloudreve](https://cloudreve.org)

## Prequest:
Note: this script directly operates on databases instead of via rest-api. Do backup before any action.
- access to nextcloud data dir 
- access to nextcloud database
- access to cloudreve database

## Versions
| Script Version | Cloudreve Version | Nextcloud Version |
|----------------|-------------------|-------------------|
| v1.0.0         | 4.8.0             | 27                |

## Limitations
- Cloudreve does not support one user in multiple groups yet. So it's required to specify new group for user when migrating users.

## Usage