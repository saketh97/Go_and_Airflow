from datetime import datetime
from pathlib import Path
import shlex

from airflow import DAG
from airflow.operators.bash import BashOperator


GO_SOURCE = Path(__file__).resolve().parents[1] / "Go_hashing.go"

with DAG(
    dag_id="go_hashing_workflow",
    description="Run the Go patient ID hashing example",
    start_date=datetime(2024, 1, 1),
    schedule=None,
    catchup=False,
    tags=["go"],
) as dag:
    run_go_hashing = BashOperator(
        task_id="run_go_hashing",
        bash_command=f"go run {shlex.quote(str(GO_SOURCE))}",
    )
