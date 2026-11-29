// The player in Android's notification shade and on the lock screen, and the
// foreground service that keeps the app's audio playing while it is not on
// screen: the session's transport controls reach Go as events, and Go tells
// back what plays, where it is, and whether it is playing.

package dev.mygo

import android.app.Notification
import android.app.NotificationChannel
import android.app.NotificationManager
import android.app.PendingIntent
import android.app.Service
import android.content.Context
import android.content.Intent
import android.content.pm.ServiceInfo
import android.media.AudioAttributes
import android.media.AudioFocusRequest
import android.media.AudioManager
import android.os.Build
import android.os.IBinder
import android.os.PowerManager
import androidx.core.app.NotificationCompat
import androidx.core.content.ContextCompat
import androidx.media.app.NotificationCompat as MediaNotificationCompat
import androidx.media.session.MediaButtonReceiver
import android.support.v4.media.MediaMetadataCompat
import android.support.v4.media.session.MediaSessionCompat
import android.support.v4.media.session.PlaybackStateCompat
import org.json.JSONObject

/** The music notification: its session, its state, and the service behind it. */
class MediaSessionPlugin : MyGoPlugin {
    init {
        instance = this
    }

    override fun call(method: String, args: JSONObject, reply: PluginReply) {
        when (method) {
            "start" -> {
                askNotifications()
                MediaPlaybackService.start(PluginHost.context)
                MediaPlaybackService.pending = args
                reply.success(null)
            }
            "update" -> {
                MediaPlaybackService.update(args)
                reply.success(null)
            }
            "stop" -> {
                MediaPlaybackService.stop(PluginHost.context)
                reply.success(null)
            }
            else -> reply.failure(PluginFailure("UnknownMethod", method))
        }
    }

    companion object {
        internal var instance: MediaSessionPlugin? = null

        /** Hears the notification's buttons, and the system's, in Go. */
        internal fun command(action: String, position: Long = 0) {
            PluginHost.emit("mediasession", "command", mapOf("action" to action, "position" to position))
        }

        /** The notification needs the user's leave from Android 13: asked once, without holding up the call. */
        private fun askNotifications() {
            if (Build.VERSION.SDK_INT < 33) return
            val c = PluginHost.context
            if (c.checkSelfPermission("android.permission.POST_NOTIFICATIONS") == android.content.pm.PackageManager.PERMISSION_GRANTED) return
            PluginHost.requestPermissions(arrayOf("android.permission.POST_NOTIFICATIONS")) { }
        }
    }
}

/** The foreground service that holds the session, and keeps the process, and its audio, alive. */
class MediaPlaybackService : Service() {
    private var session: MediaSessionCompat? = null
    private var focus: AudioManager? = null
    private var focusRequest: AudioFocusRequest? = null
    private var wake: PowerManager.WakeLock? = null
    private var playing = false
    private var title = ""
    private var artist = ""
    private var album = ""
    private var duration = 0L
    private var position = 0L

    override fun onBind(intent: Intent?): IBinder? = null

    override fun onCreate() {
        super.onCreate()
        instance = this
        channel()
        val s = MediaSessionCompat(this, "mygo-cloudmusic")
        s.setCallback(object : MediaSessionCompat.Callback() {
            override fun onPlay() = MediaSessionPlugin.command("play")
            override fun onPause() = MediaSessionPlugin.command("pause")
            override fun onStop() = MediaSessionPlugin.command("pause")
            override fun onSkipToNext() = MediaSessionPlugin.command("next")
            override fun onSkipToPrevious() = MediaSessionPlugin.command("prev")
            override fun onSeekTo(pos: Long) = MediaSessionPlugin.command("seek", pos)
        })
        s.isActive = true
        session = s
        focus = getSystemService(Context.AUDIO_SERVICE) as AudioManager
        wake = (getSystemService(Context.POWER_SERVICE) as PowerManager)
            .newWakeLock(PowerManager.PARTIAL_WAKE_LOCK, "mygo:playback").apply { setReferenceCounted(false) }
        pending?.let { apply(it) }
        pending = null
        startForegroundNow()
    }

    override fun onStartCommand(intent: Intent?, flags: Int, startId: Int): Int {
        // A button of the notification opens the service with its command,
        // and a headset's opens a MediaButtonReceiver's intent here.
        intent?.getStringExtra("command")?.let { MediaSessionPlugin.command(it) }
        MediaButtonReceiver.handleIntent(session, intent)
        startForegroundNow()
        return START_STICKY
    }

    override fun onDestroy() {
        wake?.takeIf { it.isHeld }?.release()
        session?.isActive = false
        session?.release()
        session = null
        instance = null
        super.onDestroy()
    }

    private fun startForegroundNow() {
        val n = notification()
        if (Build.VERSION.SDK_INT >= 34) {
            startForeground(ID, n, ServiceInfo.FOREGROUND_SERVICE_TYPE_MEDIA_PLAYBACK)
        } else {
            startForeground(ID, n)
        }
    }

    /** Go's account of what plays, its place, and whether it does. */
    internal fun apply(args: JSONObject) {
        title = args.optString("title", title)
        artist = args.optString("artist", artist)
        album = args.optString("album", album)
        duration = (args.optDouble("duration", 0.0) * 1000).toLong()
        position = (args.optDouble("position", 0.0) * 1000).toLong()
        val wasPlaying = playing
        playing = args.optBoolean("playing", playing)
        val s = session ?: return
        s.setMetadata(
            MediaMetadataCompat.Builder()
                .putString(MediaMetadataCompat.METADATA_KEY_TITLE, title)
                .putString(MediaMetadataCompat.METADATA_KEY_ARTIST, artist)
                .putString(MediaMetadataCompat.METADATA_KEY_ALBUM, album)
                .putLong(MediaMetadataCompat.METADATA_KEY_DURATION, duration)
                .build(),
        )
        s.setPlaybackState(
            PlaybackStateCompat.Builder()
                .setActions(
                    PlaybackStateCompat.ACTION_PLAY or PlaybackStateCompat.ACTION_PAUSE or
                        PlaybackStateCompat.ACTION_PLAY_PAUSE or PlaybackStateCompat.ACTION_STOP or
                        PlaybackStateCompat.ACTION_SKIP_TO_NEXT or PlaybackStateCompat.ACTION_SKIP_TO_PREVIOUS or
                        PlaybackStateCompat.ACTION_SEEK_TO,
                )
                .setState(
                    if (playing) PlaybackStateCompat.STATE_PLAYING else PlaybackStateCompat.STATE_PAUSED,
                    position,
                    if (playing) 1f else 0f,
                )
                .build(),
        )
        if (playing && !wasPlaying) {
            holdFocus()
            if (wake?.isHeld != true) wake?.acquire()
        } else if (!playing && wasPlaying) {
            if (wake?.isHeld == true) wake?.release()
        }
        (getSystemService(Context.NOTIFICATION_SERVICE) as NotificationManager).notify(ID, notification())
    }

    private fun holdFocus() {
        val fm = focus ?: return
        if (Build.VERSION.SDK_INT >= 26) {
            val req = AudioFocusRequest.Builder(AudioManager.AUDIOFOCUS_GAIN)
                .setAudioAttributes(
                    AudioAttributes.Builder()
                        .setUsage(AudioAttributes.USAGE_MEDIA)
                        .setContentType(AudioAttributes.CONTENT_TYPE_MUSIC).build(),
                )
                .setOnAudioFocusChangeListener { change ->
                    if (change == AudioManager.AUDIOFOCUS_LOSS || change == AudioManager.AUDIOFOCUS_LOSS_TRANSIENT) {
                        MediaSessionPlugin.command("pause")
                    }
                }
                .build()
            focusRequest = req
            fm.requestAudioFocus(req)
        } else {
            @Suppress("DEPRECATION")
            fm.requestAudioFocus(null, AudioManager.STREAM_MUSIC, AudioManager.AUDIOFOCUS_GAIN)
        }
    }

    private fun channel() {
        if (Build.VERSION.SDK_INT < 26) return
        val nm = getSystemService(Context.NOTIFICATION_SERVICE) as NotificationManager
        if (nm.getNotificationChannel(CHANNEL) != null) return
        nm.createNotificationChannel(
            NotificationChannel(CHANNEL, "正在播放", NotificationManager.IMPORTANCE_LOW).apply {
                setShowBadge(false)
                enableVibration(false)
            },
        )
    }

    private fun notification(): Notification {
        val b = NotificationCompat.Builder(this, CHANNEL)
            .setSmallIcon(applicationInfo.icon)
            .setContentTitle(title.ifEmpty { "MyGo 云音乐" })
            .setContentText(listOfNotNull(artist.ifEmpty { null }, album.ifEmpty { null }).joinToString(" · "))
            .setVisibility(NotificationCompat.VISIBILITY_PUBLIC)
            .setShowWhen(false)
            .setOnlyAlertOnce(true)
            .setContentIntent(open())
        if (duration > 0) {
            b.setProgress(duration.toInt(), position.toInt(), false)
        }
        val style = MediaNotificationCompat.MediaStyle()
            .setMediaSession(session?.sessionToken)
            .setShowActionsInCompactView(0, 1, 2)
        b.addAction(android.R.drawable.ic_media_previous, "上一首", action("prev", 1))
        if (playing) {
            b.addAction(android.R.drawable.ic_media_pause, "暂停", action("pause", 2))
        } else {
            b.addAction(android.R.drawable.ic_media_play, "播放", action("play", 2))
        }
        b.addAction(android.R.drawable.ic_media_next, "下一首", action("next", 3))
        b.setStyle(style)
        return b.build()
    }

    private fun open(): PendingIntent {
        val i = Intent(this, MyGoActivity::class.java).apply {
            flags = Intent.FLAG_ACTIVITY_SINGLE_TOP or Intent.FLAG_ACTIVITY_CLEAR_TOP
        }
        return PendingIntent.getActivity(this, 0, i, PendingIntent.FLAG_UPDATE_CURRENT or PendingIntent.FLAG_IMMUTABLE)
    }

    /** A button's press goes to the session, which Go hears as a command. */
    private fun action(name: String, code: Int): PendingIntent {
        val i = Intent(this, MediaPlaybackService::class.java).apply {
            action = ACTION
            putExtra("command", name)
        }
        return PendingIntent.getService(this, code, i, PendingIntent.FLAG_UPDATE_CURRENT or PendingIntent.FLAG_IMMUTABLE)
    }

    companion object {
        private const val ID = 0x4d59
        private const val CHANNEL = "mygo.playback"
        private const val ACTION = "dev.mygo.MEDIA_COMMAND"
        internal var instance: MediaPlaybackService? = null
        internal var pending: JSONObject? = null

        internal fun start(context: Context) {
            val i = Intent(context, MediaPlaybackService::class.java)
            ContextCompat.startForegroundService(context, i)
        }

        internal fun update(args: JSONObject) {
            val s = instance
            if (s == null) {
                pending = args
                return
            }
            s.apply(args)
        }

        internal fun stop(context: Context) {
            context.stopService(Intent(context, MediaPlaybackService::class.java))
        }
    }
}
