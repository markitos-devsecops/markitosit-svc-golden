tests:
	bash bin/app/tests.sh

git-hook:
	bash bin/support/githook.sh

proto:
	bash bin/app/proto.sh

database-start:
	bash bin/database/start.sh

database-stop:
	bash bin/database/stop.sh