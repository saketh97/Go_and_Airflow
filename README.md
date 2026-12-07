## FLOW



![Airflow task log after a successful DAG run](output.png)



1. Docker builds the Airflow image.
The Dockerfile starts from Airflow 2.10.5 with Python 3.12 and installs Go, so the Airflow container can execute the Go program.
2. Compose starts Airflow.
The docker-compose.yml runs airflow standalone, makes the UI available at http://localhost:8080, and keeps Airflow’s data in a named Docker volume.
3. Airflow can see the project files.
Compose mounts the DAG folder into the container and mounts Go\_hashing.go beside it. The DAG builds the Go source path relative to its own location.
4. Airflow loads the DAG.
It scans the DAG folder and finds go\_hashing\_workflow. Since its schedule is None, it runs only when someone triggers it in the UI.
5. The task runs the Go program.
The DAG’s BashOperator runs go run on the Go file inside the container. The Go program uses three worker goroutines to process the sample patient IDs and produce HMAC-SHA256 hashes.
6. You inspect the run in the UI.
Airflow records the DAG run and task status. Select the task in the UI to see its logs, including the program’s output. Standalone also creates an admin account and writes its password to a file in the container.
