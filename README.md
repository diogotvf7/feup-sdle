# SDLE


To run the project you can use the Makefile Provided. The following commands are available:

 - **make start** : It will start every component of the project (clients, routers, servers)

 - **make start_servers** : Start the servers

 - **make start_clients** : Start the clients

 - **make start_routers** : Start the routers

 - **make clean_db** : If you want a fresh start you can use this command to clear all the database files created from previous runs. Note: ***make start*** does not do this by default


 **Important notes:**

The makefile is launching the scripts present in :
    
 - src/client 
 - src/server/main
 - src/router

As you can see there are for each directory, three different scripts. Adjust the one you want to launch in the makefile considering your OS. The three scripts created are:

 - *.sh : Used for development on Linux Ubuntu with Gnome Terminal
 - *_arch.sh : Used for development on Linux Endeavour with Xfce terminal
 - *w.sh: Used for development on Windows

 These were the ones created as these were the three distinct development environments carried on throughout the project.

PS: We know professor uses MacOS but we have no idea how to launch a terminal or how to use a makefile there, we are sorry for that :)

 **config.json** : File that contains the default servers and routers. IMPORTANT: The scripts that launch the servers/routers does not read this file, so if you want to add/remove one of them in the initial configuration you not only have to remove it here from the config.json, but also in the script that will launch the servers/routers themselves




