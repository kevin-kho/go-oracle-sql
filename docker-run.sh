docker run --name oracle-19c \
-p 1521:1521 \
-p 5500:5500 \
-e ORACLE_SID=$ORACLE_SID \
-e ORACLE_PWD=$ORACLE_PWD \
-v /home/kho/OracleDb/oracle-19c/oradata/:/opt/oracle/oradata \
doctorkirk/oracle-19c
