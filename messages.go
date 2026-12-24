package main

// Narrative from Sherlock Holmes Adventures by Michael W. Bayley,
// OpenDoors version 3.00 by Stephen Hurd and BBSFiles.com.
const (
	sunny = "        It is currently 1:00 PM and you are standing on the steps of\r\n" +
		"        221B Baker Street.  The sun is shining and a light breeze is\r\n" +
		"        blowing in off the Thames.\r\n"
	lunch = "        It is has just turned the hour of one as you walk out of your\r\n" +
		"        apartment on Baker Street.  You can still feel the weight of\r\n" +
		"        Mrs. Hudsons lunch as you walk down the steps.  The traffic\r\n" +
		"        is light for the time of day.  You are anxious to start the\r\n" +
		"        case.\r\n"
	rain = "        The church clock on Hide Street chimes the hour of one as you\r\n" +
		"        exit your Baker Street abode.  The streets are all but empty\r\n" +
		"        as the rain continues to fall.  One look at Watson tells you\r\n" +
		"        that he will not enjoy this case.\r\n"
	sealed = "        A bobby stands in front of the building.  He snaps smartly to\r\n" +
		"        attention as you walk up.  He says 'Good day sir, sorry but\r\n" +
		"        Inspector Lestrade says that this place is to remainded sealed'.\r\n"
	unknown = "        Watson turns to you and says 'What in blazes are you mumbling\r\n" +
		"        about now Holmes'.\r\n"
	messenger = "\r\n" +
		"        A messenger rides up to you on a bicycle and asks 'Are you Mr.\r\n" +
		"        Sherlock Holmes?'.  You till him you are and he hands you a\r\n" +
		"        note.  The note reads:\r\n" +
		"\r\n"
	solvedByYard = "        Dear Mr. Holmes.\r\n" +
		"\r\n" +
		"        It gives me great pleasure to tell you that we at Scotland Yard\r\n" +
		"        have solved the case.  You, in your usual lazy way, must have\r\n" +
		"        spent most of the night at the opium den.  If you are interested\r\n" +
		"        in the solution of the case, consult tomorrow mornings copy of\r\n" +
		"        The West London Tribune.\r\n" +
		"\r\n" +
		"                                        Yours Truly,\r\n" +
		"\r\n" +
		"                                        Inspector Lestrade\r\n"
	exiled = "        Dear Sherlock,\r\n" +
		"\r\n" +
		"        Although I am aware that you felt that the defendant was innocent,\r\n" +
		"        I must inform you that your efforts are too late.  The defendant\r\n" +
		"        was shipped out tonight to a penal institution in Devils Island.\r\n" +
		"        Any further efforts on your part will be waisted, as you know as\r\n" +
		"        well as I do, since no person has ever returned from this penal.\r\n" +
		"        colony.\r\n" +
		"\r\n" +
		"                                        Regretfully yours,\r\n" +
		"\r\n" +
		"                                        Sir Reginald Davidson\r\n" +
		"                                        Attorney at law.\r\n"
	executed = "        Dear Mr. Holmes\r\n" +
		"\r\n" +
		"        This note is to inform you that at 11:00 PM on this date, the\r\n" +
		"        defendant was executed.  It is therefore fruitless for you to\r\n" +
		"        continue the investigation.\r\n" +
		"\r\n" +
		"                                        Cordially,\r\n" +
		"\r\n" +
		"                                        Gregory R. Owens Esq.\r\n" +
		"                                        1st Superior Court Judge\r\n"
	tooLate = "\r\n" +
		"        'Well Holmes, you flubbed another one' says Watson. 'Might\r\n" +
		"        just as well go home and go back to your needles'.\r\n" +
		"\r\n"
	returnHome = "        As you walk in to your apartments at 221B Baker St. Mrs. Hudson\r\n" +
		"        meets you at the door.  'Oh Mr. Holmes!  The Inspector from\r\n" +
		"        Scotland Yard arrived here just a few minutes ago.  He is waiting\r\n" +
		"        for you in your rooms'.\r\n" +
		"\r\n" +
		"        After walking up the steps, you enter to find Lestrade sitting in\r\n" +
		"        one of your easy chair.  'Well Holmes', he says, 'so you think\r\n" +
		"        you've solved the case. Well then...\r\n" +
		"\r\n"
	wrong = "        Lestrade gets up from the chair and smiles.  'Well Mr. Holmes,\r\n" +
		"        I hate to disappoint you, but I have proof down at the Yard that\r\n" +
		"        what you say isn't true.  Leave it to amateurs to go putting\r\n" +
		"        their nose where it doesn't belong'.  He walks to the door and\r\n" +
		"        exits.  You are left with your thoughts as to what went wrong.\r\n"
	correct = "        'By God!', exclaims Lestrade, 'Mr. Holmes I don't know how you\r\n" +
		"        continue to solve these crimes'.  He gets up and walks to the\r\n" +
		"        door.  Just as he is about to leave, you say 'Why Inspector,\r\n" +
		"        I thought you knew.  It's elementary my friend, it's elementary'.\r\n" +
		"\r\n" +
		"        The Inspector leaves and you settle down by the open window and\r\n" +
		"        begin to play your violin.\r\n"
	badCabAddress = "        The cabby gives you a dirty look and says to Watson 'Your\r\n" +
		"        friend been drinkin has he!', 'I can't understand a word\r\n" +
		"        he says'.\r\n"
	alreadyThere = "        Watson looks at you and frowns.  'Holmes', he says, 'I see you've\r\n" +
		"        been hitting the needle again.  We're already there'.\r\n"
	noCab = "        Watson looks at you and frowns.  'Holmes', he says, 'There is\r\n" +
		"        nothing better I'd like to do, but theres not a cab in sight'.\r\n"
	expensiveCab = "        The cab driver says 'That'll be %s%d%s pounds, gentlemen'.  Watson\r\n" +
		"        pulls out the money and counts it.  'We don't seem to have'.\r\n" +
		"        that much!' he says.  The cabby gives you a dirty look, says\r\n" +
		"        'We don't drive you for bloody free, you know', turns and drives\r\n" +
		"        off.\r\n"
	cabRide = "        You hop in the cab and enjoy the ride through the streets of London.\r\n" +
		"        As you exit, you feel refreshed.\r\n"
	noBrief = "          Well Sherlock, you took this case as a bet.  The problem is\r\n" +
		"        that you don't get any clues as to what the case is about.\r\n" +
		"\r\n" +
		"                                                Good luck,\r\n" +
		"\r\n"
	noFerry = "        Watson turns to look at you.  'Are you halucinating again Holmes',\r\n" +
		"        he says, 'We can't ride the ferry, because we aren't at the\r\n" +
		"        the Yorktown Ferry'.\r\n"
	expensiveFerry = "        The man at the ticket window looks up and says 'That'll be 5\r\n" +
		"        pounds mates'.  Watson digs through his pockets for a while and\r\n" +
		"        then turns to you and says 'Holmes! We don't seem to have 5\r\n" +
		"        pounds left'.\r\n"
	smooth = "        After boarding the ferry, you relax during the 20 minute crossing\r\n" +
		"        to West Landing.  You feel refreshed as you exit.\r\n"
	storm = "        It is quite stormy as you board the ferry.  The boat tosses and\r\n" +
		"        turns during the entire crossing.  Due to the high winds the ferry\r\n" +
		"        has trouble docking and you loose precious time.\r\n"
	needles = "        The trip aboard the ferry is long and slow.  You decide you need\r\n" +
		"        a little excitement.  You retire to a private cabin and your\r\n" +
		"        needles.  Later as you walk down the gangway at West Landing, you\r\n" +
		"        feel tired.\r\n"
	badAddress = "        Watson turns a gives you a funny look.  'I can't understand\r\n" +
		"        where it is you want to go Holmes', he says.\r\n"
	notSealed = "        Watson tells you that this is not a sealed location and that\r\n" +
		"        you should put your passes back in your pocket.\r\n"
	noPass = "        Watson looks exasperated and says 'Holmes! You know we don't\r\n" +
		"        have any passes left.  Let's get out of here'.\r\n"
	admit = "        You walk politely up to the policeman and hand him one of the\r\n" +
		"        passes that Inspector Gregson gave you.  He reads it quickly\r\n" +
		"        and let's you in.\r\n"
	askTime   = "        You ask Watson 'How are we doing old chap'.\r\n"
	watchTime = "        He pulls his pocket watch out and looks at it and says 'It is\r\n" +
		"        %s%d:%2d%s and we have %s%d\x9c%s left'.\r\n"
	lostWatch = "        He fumbles through his pockets mumbling 'Where did I put that\r\n" +
		"        thing'.  Finally he finds it, looks up grinning at you and says\r\n" +
		"        'It's %s%d:%2d%s and we have %s%d\x9c%s left'.\r\n"
	smashWatch = "        He reaches into his pockets, pulls out his watch and promptly\r\n" +
		"        drops it on the ground where it smashes into a million pieces.\r\n" +
		"        After muttering something to himself, he turns to you and says\r\n" +
		"        'We have %s%d\x9c%s left'.\r\n"
	noWatch = "        Well Holmes we have %s%d\x9c%s left'.\r\n"
)
